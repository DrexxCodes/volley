// Package runner executes a list of requests in order, optionally several
// times, collecting test results. It knows nothing about how a request is
// executed: the caller supplies an ExecFunc.
package runner

import (
	"context"
	"time"

	"volley/backend/models"
)

// Item is one request to run, with the tree path it came from.
type Item struct {
	Path    string
	Request models.Request
}

// ExecFunc sends one request and returns its response (never nil).
type ExecFunc func(ctx context.Context, req models.Request, path string) *models.Response

// Run executes items cfg.Iterations times. progress is called after every
// request and may be nil.
func Run(ctx context.Context, items []Item, cfg models.RunConfig, exec ExecFunc, progress func(models.RunResult)) models.RunSummary {
	start := time.Now()
	sum := models.RunSummary{Results: []models.RunResult{}}
	iterations := cfg.Iterations
	if iterations < 1 {
		iterations = 1
	}
loop:
	for it := 1; it <= iterations; it++ {
		for _, item := range items {
			if ctx.Err() != nil {
				sum.Cancelled = true
				break loop
			}
			resp := exec(ctx, item.Request, item.Path)
			if resp.Cancelled {
				sum.Cancelled = true
				break loop
			}
			res := toResult(it, item, resp)
			sum.Results = append(sum.Results, res)
			sum.Total++
			sum.TestsPassed += res.Passed
			sum.TestsFailed += res.Failed
			ok := res.Error == "" && res.Failed == 0
			if ok {
				sum.Passed++
			} else {
				sum.Failed++
			}
			if progress != nil {
				progress(res)
			}
			if !ok && cfg.StopOnFail {
				break loop
			}
			if cfg.DelayMs > 0 && !sleep(ctx, time.Duration(cfg.DelayMs)*time.Millisecond) {
				sum.Cancelled = true
				break loop
			}
		}
	}
	sum.DurationMs = float64(time.Since(start).Microseconds()) / 1000
	return sum
}

func toResult(iteration int, item Item, resp *models.Response) models.RunResult {
	res := models.RunResult{
		Iteration: iteration, Path: item.Path, Name: item.Request.Name,
		Method: item.Request.Method, URL: resp.Sent.URL,
		Status: resp.Status, StatusText: resp.StatusText,
		TimeMs: resp.Timing.Total, Size: resp.Size, Error: resp.Error,
		Tests: resp.Tests,
	}
	if res.URL == "" {
		res.URL = item.Request.URL
	}
	if res.Tests == nil {
		res.Tests = []models.TestResult{}
	}
	for _, t := range res.Tests {
		if t.Passed {
			res.Passed++
		} else {
			res.Failed++
		}
	}
	return res
}

// sleep waits for d or until ctx ends. It reports whether the full wait
// elapsed.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}
