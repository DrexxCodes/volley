package cloud

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"volley/backend/httpengine"
	"volley/backend/models"
)

// runBody is the request a worker accepts (see cloud/relay/worker).
type runBody struct {
	Method          string              `json:"method"`
	URL             string              `json:"url"`
	Headers         map[string][]string `json:"headers"`
	Body            []byte              `json:"body"`
	TimeoutMs       int                 `json:"timeoutMs"`
	FollowRedirects bool                `json:"followRedirects"`
	VerifyTLS       bool                `json:"verifyTls"`
	Repeat          int                 `json:"repeat"`
	Concurrency     int                 `json:"concurrency"`
}

// RemoteOptions are the request settings forwarded to the workers.
type RemoteOptions struct {
	TimeoutMs       int
	FollowRedirects bool
	VerifyTLS       bool
}

// RemoteRun sends one prepared request from every chosen region at once.
// A region that fails reports its own error; the others still return.
func (c *Client) RemoteRun(ctx context.Context, spec httpengine.Spec, opt RemoteOptions, cfg models.RemoteRunConfig) ([]models.RemoteRegionResult, error) {
	if !c.Linked() {
		return nil, errors.New("link your Volley account to test from remote regions")
	}
	if len(cfg.Regions) == 0 {
		return nil, errors.New("choose at least one region")
	}
	c.mu.Lock()
	known := len(c.workerURLs) > 0
	c.mu.Unlock()
	if !known {
		if _, err := c.Regions(ctx); err != nil {
			return nil, err
		}
	}
	hdr := map[string][]string{}
	for _, h := range spec.Headers {
		if h.Enabled && h.Key != "" {
			hdr[h.Key] = append(hdr[h.Key], h.Value)
		}
	}
	body := runBody{
		Method: spec.Method, URL: httpengine.NormalizeURL(spec.URL), Headers: hdr, Body: spec.Body,
		TimeoutMs: opt.TimeoutMs, FollowRedirects: opt.FollowRedirects, VerifyTLS: opt.VerifyTLS,
		Repeat: cfg.Repeat, Concurrency: cfg.Concurrency,
	}

	results := make([]models.RemoteRegionResult, len(cfg.Regions))
	var wg sync.WaitGroup
	for i, slug := range cfg.Regions {
		wg.Add(1)
		go func(i int, slug string) {
			defer wg.Done()
			res := models.RemoteRegionResult{Region: slug, Samples: []models.RemoteTiming{}, Headers: []models.KeyValue{}}
			c.mu.Lock()
			base := strings.TrimRight(c.workerURLs[slug], "/")
			c.mu.Unlock()
			if base == "" {
				res.Error = "this region is not available to your account"
				results[i] = res
				return
			}
			rctx, cancel := context.WithTimeout(ctx, time.Duration(opt.TimeoutMs+15000)*time.Millisecond)
			defer cancel()
			var out models.RemoteRegionResult
			err := c.requestTo(rctx, base+"/v1/run", http.MethodPost, body, &out, true)
			if err != nil {
				res.Error = err.Error()
				results[i] = res
				return
			}
			out.Region = slug
			if out.Samples == nil {
				out.Samples = []models.RemoteTiming{}
			}
			if out.Headers == nil {
				out.Headers = []models.KeyValue{}
			}
			results[i] = out
		}(i, slug)
	}
	wg.Wait()
	return results, nil
}
