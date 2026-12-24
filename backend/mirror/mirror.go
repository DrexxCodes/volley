// Package mirror records the HTTP traffic of a port. Watch mode reads packets
// for a port on this machine without touching the app. Forward mode is a
// reverse proxy, for targets on the LAN and requests from other devices.
package mirror

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"volley/backend/httpengine"
)

const (
	maxEntries = 500
	maxBody    = 256 << 10 // bytes of each body kept; traffic itself is never cut
)

// Config says what to mirror and where to listen.
type Config struct {
	Watch      bool   `json:"watch"` // only TargetPort is used
	TargetHost string `json:"targetHost"`
	TargetPort int    `json:"targetPort"`
	HTTPS      bool   `json:"https"`
	ListenPort int    `json:"listenPort"`
	LAN        bool   `json:"lan"` // accept requests from other devices
}

// Status describes the mirror.
type Status struct {
	Running bool     `json:"running"`
	URLs    []string `json:"urls"`
	Target  string   `json:"target"`
	Watch   bool     `json:"watch"`
	Error   string   `json:"error"`
}

// Header is one header line.
type Header struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Message is the captured half of an exchange.
type Message struct {
	Headers   []Header `json:"headers"`
	Body      string   `json:"body"`
	Binary    bool     `json:"binary"`
	Truncated bool     `json:"truncated"`
	Size      int64    `json:"size"`
}

// Entry is one request and what came back.
type Entry struct {
	ID       int     `json:"id"`
	ReplayOf int     `json:"replayOf"`
	Time     int64   `json:"time"` // unix milliseconds
	Client   string  `json:"client"`
	Method   string  `json:"method"`
	URI      string  `json:"uri"`
	Proto    string  `json:"proto"`
	Done     bool    `json:"done"`
	Status   int     `json:"status"`
	Error    string  `json:"error"`
	WaitMs   float64 `json:"waitMs"`  // until response headers
	TotalMs  float64 `json:"totalMs"` // until the last byte
	Request  Message `json:"request"`
	Response Message `json:"response"`

	target  *url.URL
	reqBody []byte // exact bytes, for replay
}

// capture keeps the first maxBody bytes and counts the rest.
type capture struct {
	buf  bytes.Buffer
	size int64
}

func (c *capture) Write(p []byte) (int, error) {
	c.size += int64(len(p))
	if room := maxBody - c.buf.Len(); room > 0 {
		c.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (c *capture) message(h http.Header) Message {
	b := c.buf.Bytes()
	m := Message{Headers: headerList(h), Size: c.size, Truncated: c.size > int64(len(b))}
	text := b
	if m.Truncated { // don't call text binary because a rune was cut in half
		for i := 0; i < utf8.UTFMax && len(text) > 0 && !utf8.Valid(text); i++ {
			text = text[:len(text)-1]
		}
	}
	if utf8.Valid(text) && bytes.IndexByte(text, 0) < 0 {
		m.Body = string(text)
	} else {
		m.Binary = true
	}
	return m
}

func headerList(h http.Header) []Header {
	out := []Header{}
	for k, vs := range h {
		for _, v := range vs {
			out = append(out, Header{k, v})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Mirror owns the listener and the history.
type Mirror struct {
	onEntry func(Entry) // summary (no headers or bodies), on start and finish

	ctl       sync.Mutex // serialises Start and Stop
	stopWatch func()
	srv       *http.Server
	cancel    context.CancelFunc

	mu      sync.Mutex
	status  Status
	entries []*Entry
	nextID  int
	tr      *http.Transport
}

// New builds an idle mirror.
func New(onEntry func(Entry)) *Mirror {
	return &Mirror{onEntry: onEntry, status: Status{URLs: []string{}}}
}

func isLocal(host string) bool {
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

// Start begins listening. A running mirror is stopped first.
func (m *Mirror) Start(c Config) (Status, error) {
	if c.Watch {
		return m.startWatch(c.TargetPort)
	}
	host := strings.Trim(strings.TrimSpace(c.TargetHost), "[]")
	if host == "" {
		host = "localhost"
	}
	if strings.ContainsAny(host, "/?#@ ") {
		return m.Status(), errors.New("enter a host name or IP address only, without http:// or a path")
	}
	if !isLocal(host) && strings.Contains(host, ".") {
		ips, err := net.LookupIP(host)
		if err != nil || len(ips) == 0 || !isLocal(ips[0].String()) {
			return m.Status(), errors.New("the target must be this machine or a device on your local network")
		}
	}
	if c.TargetPort < 1 || c.TargetPort > 65535 || c.ListenPort < 1 || c.ListenPort > 65535 {
		return m.Status(), errors.New("ports must be between 1 and 65535")
	}
	if c.TargetPort == c.ListenPort && (host == "localhost" || strings.HasSuffix(host, ".localhost") || net.ParseIP(host).IsLoopback()) {
		return m.Status(), errors.New("the mirror port and target port must differ on this machine")
	}
	m.Stop()
	m.ctl.Lock()
	defer m.ctl.Unlock()

	bind := "127.0.0.1"
	if c.LAN {
		bind = ""
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(bind, strconv.Itoa(c.ListenPort)))
	if err != nil {
		return m.Status(), errors.New("cannot listen on port " + strconv.Itoa(c.ListenPort) + ": " + err.Error())
	}
	target := &url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(c.TargetPort))}
	if c.HTTPS {
		target.Scheme = "https"
	}
	tr := &http.Transport{
		DialContext: httpengine.DialContext(&net.Dialer{Timeout: 10 * time.Second}),
		// Local development certificates are usually self-signed.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // targets are local or LAN only
	}
	ctx, cancel := context.WithCancel(context.Background())
	srv := &http.Server{
		Handler:           m.handler(target, tr),
		BaseContext:       func(net.Listener) context.Context { return ctx },
		ReadHeaderTimeout: 30 * time.Second,
	}
	st := Status{Running: true, Target: target.String(), URLs: []string{"http://localhost:" + strconv.Itoa(c.ListenPort)}}
	if c.LAN {
		addrs, _ := net.InterfaceAddrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				st.URLs = append(st.URLs, "http://"+net.JoinHostPort(n.IP.String(), strconv.Itoa(c.ListenPort)))
			}
		}
	}
	m.srv, m.cancel = srv, cancel
	m.mu.Lock()
	m.status, m.tr = st, tr
	m.mu.Unlock()
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("mirror: %v", err)
		}
	}()
	return st, nil
}

func localTarget(port int) *url.URL {
	return &url.URL{Scheme: "http", Host: net.JoinHostPort("localhost", strconv.Itoa(port))}
}

func (m *Mirror) startWatch(port int) (Status, error) {
	if port < 1 || port > 65535 {
		return m.Status(), errors.New("ports must be between 1 and 65535")
	}
	m.Stop()
	m.ctl.Lock()
	defer m.ctl.Unlock()
	sn, err := openSniffer(port)
	if err != nil {
		return m.Status(), err
	}
	stop, done := make(chan struct{}), make(chan struct{})
	m.stopWatch = func() { close(stop); <-done }
	st := Status{Running: true, Watch: true, URLs: []string{}, Target: localTarget(port).String()}
	m.mu.Lock()
	m.status = st
	m.tr = &http.Transport{DialContext: httpengine.DialContext(&net.Dialer{Timeout: 10 * time.Second})}
	m.mu.Unlock()
	go func() {
		defer close(done)
		m.watch(sn, port, stop)
	}()
	return st, nil
}

// Stop releases the port and drops open connections. History is kept.
func (m *Mirror) Stop() Status {
	m.ctl.Lock()
	defer m.ctl.Unlock()
	if m.stopWatch != nil {
		m.stopWatch()
		m.stopWatch = nil
	}
	if m.srv != nil {
		m.cancel() // also ends upgraded (WebSocket) connections
		_ = m.srv.Close()
		m.srv = nil
	}
	m.mu.Lock()
	m.status = Status{URLs: []string{}}
	m.mu.Unlock()
	return m.Status()
}

// Status reports what the mirror is doing.
func (m *Mirror) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

type teeBody struct {
	io.ReadCloser
	mu  sync.Mutex
	cap capture
}

func (t *teeBody) Read(p []byte) (int, error) {
	n, err := t.ReadCloser.Read(p)
	t.mu.Lock()
	_, _ = t.cap.Write(p[:n])
	t.mu.Unlock()
	return n, err
}

type recorder struct {
	http.ResponseWriter
	cap capture
}

func (r *recorder) Write(p []byte) (int, error) {
	n, err := r.ResponseWriter.Write(p)
	_, _ = r.cap.Write(p[:n])
	return n, err
}

// Unwrap lets the proxy flush streams and hijack WebSocket upgrades.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func ms(start time.Time) float64 { return float64(time.Since(start).Microseconds()) / 1000 }

func (m *Mirror) handler(target *url.URL, tr *http.Transport) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		reqHeaders := r.Header.Clone()
		reqHeaders.Set("Host", r.Host)
		e := &Entry{
			Time: start.UnixMilli(), Client: r.RemoteAddr, Method: r.Method,
			URI: r.URL.RequestURI(), Proto: r.Proto, target: target,
			Request: Message{Headers: headerList(reqHeaders)},
		}
		m.add(e)

		body := &teeBody{ReadCloser: r.Body}
		r.Body = body
		rec := &recorder{ResponseWriter: w}
		var (
			status     int
			wait       float64
			resHeaders http.Header
			failure    string
		)
		proxy := &httputil.ReverseProxy{
			Transport:     tr,
			FlushInterval: -1,
			Rewrite: func(p *httputil.ProxyRequest) {
				p.SetURL(target)
				p.SetXForwarded()
				// Let the transport negotiate gzip so bodies are readable.
				p.Out.Header.Del("Accept-Encoding")
			},
			ModifyResponse: func(res *http.Response) error {
				status, wait, resHeaders = res.StatusCode, ms(start), res.Header.Clone()
				// Keep redirects going through the mirror.
				if loc, err := res.Location(); err == nil && loc.Host == target.Host {
					loc.Scheme, loc.Host = "", ""
					res.Header.Set("Location", loc.String())
				}
				return nil
			},
			ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
				status, wait, failure = http.StatusBadGateway, ms(start), err.Error()
				http.Error(w, "Volley mirror could not reach "+target.Host+": "+err.Error(), status)
			},
		}
		finish := func() {
			body.mu.Lock()
			req, raw := body.cap.message(reqHeaders), bytes.Clone(body.cap.buf.Bytes())
			body.mu.Unlock()
			m.update(e, func() {
				e.Request, e.reqBody = req, raw
				e.Response = rec.cap.message(resHeaders)
				e.Status, e.WaitMs, e.TotalMs, e.Error, e.Done = status, wait, ms(start), failure, true
			})
		}
		// The proxy panics with ErrAbortHandler when a stream breaks off.
		defer finish()
		proxy.ServeHTTP(rec, r)
	})
}

func (m *Mirror) add(e *Entry) {
	m.mu.Lock()
	m.nextID++
	// Never send the page a null list while the response is still pending.
	if e.Response.Headers == nil {
		e.Response.Headers = []Header{}
	}
	e.ID = m.nextID
	m.entries = append(m.entries, e)
	if len(m.entries) > maxEntries {
		m.entries = append([]*Entry(nil), m.entries[len(m.entries)-maxEntries:]...)
	}
	s := summary(e)
	m.mu.Unlock()
	m.onEntry(s)
}

func (m *Mirror) update(e *Entry, fn func()) {
	m.mu.Lock()
	fn()
	s := summary(e)
	m.mu.Unlock()
	m.onEntry(s)
}

func summary(e *Entry) Entry {
	s := *e
	s.target, s.reqBody = nil, nil
	s.Request = Message{Headers: []Header{}, Size: e.Request.Size, Truncated: e.Request.Truncated}
	s.Response = Message{Headers: []Header{}, Size: e.Response.Size}
	return s
}

// Entries lists summaries, oldest first.
func (m *Mirror) Entries() []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Entry, 0, len(m.entries))
	for _, e := range m.entries {
		out = append(out, summary(e))
	}
	return out
}

func (m *Mirror) find(id int) *Entry {
	for _, e := range m.entries {
		if e.ID == id {
			return e
		}
	}
	return nil
}

// Entry returns one exchange with headers and bodies.
func (m *Mirror) Entry(id int) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.find(id); e != nil {
		out := *e
		out.target, out.reqBody = nil, nil
		return out, nil
	}
	return Entry{}, errors.New("that request is no longer in the history")
}

// Clear empties the history.
func (m *Mirror) Clear() {
	m.mu.Lock()
	m.entries = nil
	m.mu.Unlock()
}

// Edit is what the user changed before replaying.
type Edit struct {
	Method   string   `json:"method"`
	URI      string   `json:"uri"`
	Headers  []Header `json:"headers"`
	Body     string   `json:"body"`
	KeepBody bool     `json:"keepBody"` // send the captured bytes (binary bodies)
}

// Replay sends a captured request straight to the service it was meant for
// and records the result. It works whether or not the mirror is running.
func (m *Mirror) Replay(ctx context.Context, id int, edit *Edit) (Entry, error) {
	m.mu.Lock()
	src, tr, watching := m.find(id), m.tr, m.status.Watch
	var orig Entry
	if src != nil {
		orig = *src
	}
	m.mu.Unlock()
	switch {
	case src == nil:
		return Entry{}, errors.New("that request is no longer in the history")
	case !orig.Done:
		return Entry{}, errors.New("wait for the request to finish before replaying it")
	case orig.Request.Truncated && (edit == nil || edit.KeepBody):
		return Entry{}, errors.New("the body was too large to keep, so it cannot be replayed exactly")
	}
	body := orig.reqBody
	if edit != nil {
		if !strings.HasPrefix(edit.URI, "/") {
			return Entry{}, errors.New("the path must start with /")
		}
		orig.Method, orig.URI = strings.ToUpper(strings.TrimSpace(edit.Method)), edit.URI
		orig.Request.Headers = nil
		for _, h := range edit.Headers {
			orig.Request.Headers = append(orig.Request.Headers, Header{http.CanonicalHeaderKey(h.Key), h.Value})
		}
		if !edit.KeepBody {
			body = []byte(edit.Body)
		}
	}
	var sentBody capture
	_, _ = sentBody.Write(body)
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, orig.Method, orig.target.Scheme+"://"+orig.target.Host+orig.URI, bytes.NewReader(body))
	if err != nil {
		return Entry{}, err
	}
	for _, h := range orig.Request.Headers {
		switch h.Key {
		case "Host", "Content-Length", "Connection", "Accept-Encoding", "Upgrade", "Transfer-Encoding", "Expect":
		default:
			req.Header.Add(h.Key, h.Value)
		}
	}
	sent := req.Header.Clone()
	sent.Set("Host", req.URL.Host)
	if watching {
		req.Header.Set(replayMark, "1")
	}
	start := time.Now()
	e := &Entry{
		ReplayOf: id, Time: start.UnixMilli(), Client: "Volley replay", Method: orig.Method,
		URI: orig.URI, Proto: "HTTP/1.1", target: orig.target, reqBody: bytes.Clone(sentBody.buf.Bytes()),
		Request: sentBody.message(sent),
	}
	m.add(e)
	var (
		got     capture
		status  int
		wait    float64
		headers http.Header
		failure string
	)
	res, err := tr.RoundTrip(req) // RoundTrip never follows redirects
	if err == nil {
		status, wait, headers = res.StatusCode, ms(start), res.Header
		_, err = io.Copy(&got, io.LimitReader(res.Body, 8<<20))
		res.Body.Close()
	}
	if err != nil {
		failure = err.Error()
	}
	m.update(e, func() {
		e.Response = readable(got, headers)
		e.Status, e.WaitMs, e.TotalMs, e.Error, e.Done = status, wait, ms(start), failure, true
	})
	return m.Entry(e.ID)
}
