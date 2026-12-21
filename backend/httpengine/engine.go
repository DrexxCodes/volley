package httpengine

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"volley/backend/models"
)

// Spec is a fully prepared request: variables are expanded, auth and body are
// applied. The engine adds only transport level defaults.
type Spec struct {
	Method  string
	URL     string
	Headers []models.KeyValue
	Body    []byte
}

// Engine sends requests with a shared transport. Create one per request for
// accurate cold-connection timings, or reuse one for load tests.
type Engine struct {
	opts Options
	tr   interface {
		http.RoundTripper
		CloseIdleConnections()
	}
}

// New builds an Engine.
func New(o Options) (*Engine, error) {
	tr, err := NewTransport(o)
	if err != nil {
		return nil, err
	}
	return &Engine{opts: o, tr: tr}, nil
}

// Close releases idle connections.
func (e *Engine) Close() { e.tr.CloseIdleConnections() }

// NormalizeURL adds http:// when the URL has no scheme.
func NormalizeURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.Contains(raw, "://") {
		return raw
	}
	return "http://" + strings.TrimPrefix(raw, "//")
}

// Do sends the request. It never returns an error: failures are reported in
// Response.Error so the UI can still show timings and what was sent.
func (e *Engine) Do(ctx context.Context, spec Spec) *models.Response {
	resp := models.NewResponse()
	start := time.Now()
	if e.opts.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.opts.Timeout)
		defer cancel()
	}
	tr := newTracer()
	ctx = httptrace.WithClientTrace(ctx, tr.clientTrace())

	method := strings.ToUpper(strings.TrimSpace(spec.Method))
	if method == "" {
		method = "GET"
	}
	target := NormalizeURL(spec.URL)
	var body io.Reader
	if len(spec.Body) > 0 {
		body = bytes.NewReader(spec.Body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		resp.Sent.Method, resp.Sent.URL = method, target
		classify(ctx, resp, err, e.opts)
		resp.Timing = tr.timing(start, time.Now())
		return resp
	}
	if len(spec.Body) > 0 {
		b := spec.Body
		req.ContentLength = int64(len(b))
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b)), nil }
	}
	applyHeaders(req, spec.Headers, e.opts.UserAgent)
	resp.Sent = describeSent(req, spec)

	var redirects []models.Redirect
	client := &http.Client{
		Transport: e.tr,
		Jar:       e.opts.Jar,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if !e.opts.FollowRedirects {
				return http.ErrUseLastResponse
			}
			if len(via) > e.opts.MaxRedirects {
				return fmt.Errorf("stopped after %d redirects", e.opts.MaxRedirects)
			}
			status := 0
			if next.Response != nil {
				status = next.Response.StatusCode
			}
			redirects = append(redirects, models.Redirect{
				From: via[len(via)-1].URL.String(), To: next.URL.String(), Status: status,
			})
			return nil
		},
	}

	hres, err := client.Do(req)
	if err != nil {
		if redirects != nil {
			resp.Redirects = redirects
		}
		classify(ctx, resp, err, e.opts)
		resp.Timing = tr.timing(start, time.Now())
		return resp
	}
	defer hres.Body.Close()

	var data []byte
	var readErr error
	if e.opts.DiscardBody {
		resp.Size, readErr = io.Copy(io.Discard, hres.Body)
	} else {
		limit := e.opts.MaxBodyBytes
		if limit <= 0 {
			limit = 50 << 20
		}
		data, readErr = io.ReadAll(io.LimitReader(hres.Body, limit+1))
		if int64(len(data)) > limit {
			data = data[:limit]
			resp.Truncated = true
		}
		resp.Size = int64(len(data))
	}
	end := time.Now()

	fillResponse(resp, hres, data)
	if redirects != nil {
		resp.Redirects = redirects
	}
	resp.RemoteAddr, resp.ConnReused = tr.remoteAddr, tr.reused
	resp.Timing = tr.timing(start, end)
	if readErr != nil {
		classify(ctx, resp, readErr, e.opts)
	}
	return resp
}

func applyHeaders(req *http.Request, headers []models.KeyValue, ua string) {
	for _, h := range headers {
		key := strings.TrimSpace(h.Key)
		if !h.Enabled || key == "" {
			continue
		}
		if strings.EqualFold(key, "host") {
			req.Host = h.Value
			continue
		}
		req.Header.Add(key, h.Value)
	}
	if req.Header.Get("User-Agent") == "" && ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "*/*")
	}
}

// describeSent records what goes on the wire, including headers the
// transport adds on its own.
func describeSent(req *http.Request, spec Spec) models.SentRequest {
	s := models.SentRequest{
		Method:   req.Method,
		URL:      req.URL.String(),
		Headers:  []models.KeyValue{},
		BodySize: len(spec.Body),
	}
	add := func(k, v string) { s.Headers = append(s.Headers, models.KeyValue{Key: k, Value: v, Enabled: true}) }
	host := req.Host
	if host == "" {
		host = req.URL.Host
	}
	add("Host", host)
	keys := make([]string, 0, len(req.Header))
	for k := range req.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range req.Header[k] {
			add(k, v)
		}
	}
	if req.Header.Get("Accept-Encoding") == "" && req.Method != http.MethodHead {
		add("Accept-Encoding", "gzip")
	}
	if len(spec.Body) > 0 {
		add("Content-Length", fmt.Sprint(len(spec.Body)))
		const maxPreview = 64 * 1024
		preview := spec.Body
		if len(preview) > maxPreview {
			preview = preview[:maxPreview]
		}
		if utf8.Valid(preview) {
			s.Body = string(preview)
			if len(spec.Body) > maxPreview {
				s.Body += fmt.Sprintf("\n... (%d more bytes)", len(spec.Body)-maxPreview)
			}
		} else {
			s.Body = fmt.Sprintf("[binary body, %d bytes]", len(spec.Body))
		}
	}
	return s
}
