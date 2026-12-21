package loadtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"volley/backend/httpengine"
	"volley/backend/models"
)

func opts() httpengine.Options {
	return httpengine.OptionsFromSettings(models.DefaultSettings("."), models.RequestSettings{}, nil)
}

func TestCountLimit(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt64(&hits, 1)
		if n%10 == 0 {
			w.WriteHeader(500)
			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()
	var ticks int
	res, err := Run(context.Background(), httpengine.Spec{Method: "GET", URL: srv.URL}, opts(),
		models.LoadConfig{Concurrency: 5, TotalRequests: 100}, func(models.LoadProgress) { ticks++ })
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 100 || hits != 100 {
		t.Fatalf("total=%d hits=%d", res.Total, hits)
	}
	if res.StatusCodes["200"] != 90 || res.StatusCodes["500"] != 10 || res.Errors != 10 || res.Success != 90 {
		t.Fatalf("codes=%v errors=%d success=%d", res.StatusCodes, res.Errors, res.Success)
	}
	if res.MinMs > res.P50Ms || res.P50Ms > res.P99Ms || res.P99Ms > res.MaxMs || res.RPS <= 0 || res.BytesTotal != 180 {
		t.Fatalf("stats: %+v", res)
	}
	if len(res.Series) == 0 {
		t.Fatal("series empty")
	}
}

func TestDurationAndCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { time.Sleep(5 * time.Millisecond) }))
	defer srv.Close()
	start := time.Now()
	res, err := Run(context.Background(), httpengine.Spec{Method: "GET", URL: srv.URL}, opts(),
		models.LoadConfig{Concurrency: 2, DurationSec: 1}, nil)
	if err != nil || res.Total == 0 || time.Since(start) > 3*time.Second {
		t.Fatalf("duration run: %+v %v %v", res, err, time.Since(start))
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(200 * time.Millisecond); cancel() }()
	res, _ = Run(ctx, httpengine.Spec{Method: "GET", URL: srv.URL}, opts(), models.LoadConfig{Concurrency: 2, DurationSec: 30}, nil)
	if !res.Cancelled {
		t.Fatalf("expected cancelled: %+v", res)
	}
}

func TestConnectionErrors(t *testing.T) {
	res, err := Run(context.Background(), httpengine.Spec{Method: "GET", URL: "http://127.0.0.1:1/"}, opts(),
		models.LoadConfig{Concurrency: 2, TotalRequests: 6}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Errors != 6 || res.Success != 0 || len(res.ErrorSamples) == 0 {
		t.Fatalf("%+v", res)
	}
}

func TestPercentile(t *testing.T) {
	v := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if percentile(v, 50) != 5 || percentile(v, 90) != 9 || percentile(v, 100) != 10 || percentile(v, 1) != 1 {
		t.Fatal("percentile")
	}
}
