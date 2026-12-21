package runner

import (
	"context"
	"testing"

	"volley/backend/models"
)

func fakeExec(fail map[string]bool) ExecFunc {
	return func(ctx context.Context, req models.Request, path string) *models.Response {
		r := models.NewResponse()
		r.Status, r.Sent.URL = 200, req.URL
		r.Timing.Total = 5
		r.Tests = []models.TestResult{{Name: "ok", Passed: true}}
		if fail[path] {
			r.Tests = append(r.Tests, models.TestResult{Name: "bad", Passed: false})
		}
		return r
	}
}

func items() []Item {
	return []Item{
		{Path: "a", Request: models.Request{Name: "A", URL: "u1"}},
		{Path: "b", Request: models.Request{Name: "B", URL: "u2"}},
		{Path: "c", Request: models.Request{Name: "C", URL: "u3"}},
	}
}

func TestRunIterationsAndCounts(t *testing.T) {
	var seen int
	sum := Run(context.Background(), items(), models.RunConfig{Iterations: 2}, fakeExec(map[string]bool{"b": true}), func(models.RunResult) { seen++ })
	if sum.Total != 6 || sum.Passed != 4 || sum.Failed != 2 || sum.TestsPassed != 6 || sum.TestsFailed != 2 || seen != 6 {
		t.Fatalf("%+v seen=%d", sum, seen)
	}
}

func TestStopOnFailAndCancel(t *testing.T) {
	sum := Run(context.Background(), items(), models.RunConfig{Iterations: 3, StopOnFail: true}, fakeExec(map[string]bool{"b": true}), nil)
	if sum.Total != 2 || sum.Failed != 1 {
		t.Fatalf("stop on fail: %+v", sum)
	}
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	sum = Run(ctx, items(), models.RunConfig{}, func(c context.Context, r models.Request, p string) *models.Response {
		calls++
		cancel()
		return fakeExec(nil)(c, r, p)
	}, nil)
	if !sum.Cancelled || calls != 1 {
		t.Fatalf("cancel: %+v calls=%d", sum, calls)
	}
}
