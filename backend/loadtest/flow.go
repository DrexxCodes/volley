package loadtest

// A flow is a list of steps run in order. One pass counts as one, and it
// succeeds only if every step does.

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"volley/backend/models"
)

const (
	flushEvery = 200 * time.Millisecond
	feedLimit  = 100 // outcomes shown per flush; the totals still count all
)

// Flow runs one pass for a virtual user. It reports each step as it happens.
type Flow func(ctx context.Context, user, iteration int, report func(models.StepOutcome)) error

// RunFlow repeats a flow from several virtual users. newUser builds the flow
// for one of them, so each keeps its own connections and cookies.
func RunFlow(ctx context.Context, cfg models.LoadConfig, newUser func(user int) (Flow, func(), error),
	progress func(models.LoadProgress), feed func([]models.StepOutcome)) (models.LoadResult, error) {
	conc := min(max(cfg.Concurrency, 1), maxConcurrency)
	dur := time.Duration(cfg.DurationSec) * time.Second
	if dur <= 0 && cfg.TotalRequests <= 0 {
		dur = defaultSeconds * time.Second
	}

	flows := make([]Flow, conc)
	for i := range flows {
		f, done, err := newUser(i + 1)
		if err != nil {
			return models.LoadResult{}, err
		}
		defer done()
		flows[i] = f
	}

	var (
		mu        sync.Mutex
		pending   []models.StepOutcome
		codes     = map[string]int{}
		steps     = map[int]*stepAgg{}
		next      int64
		success   int64
		failed    int64
		sumMicros int64
	)
	report := func(o models.StepOutcome) {
		mu.Lock()
		defer mu.Unlock()
		if o.Status > 0 {
			codes[strconv.Itoa(o.Status)]++
		}
		a := steps[o.Step]
		if a == nil {
			a = &stepAgg{name: o.Name}
			steps[o.Step] = a
		}
		a.ms = append(a.ms, o.Ms)
		if !o.OK {
			a.errors++
		}
		// Keep failures ahead of successes when the feed is full.
		if len(pending) < feedLimit || (!o.OK && len(pending) < 2*feedLimit) {
			pending = append(pending, o)
		}
	}
	flush := func() {
		mu.Lock()
		batch := pending
		pending = nil
		mu.Unlock()
		if len(batch) > 0 && feed != nil {
			feed(batch)
		}
	}

	start := time.Now()
	stats := make([]*workerStats, conc)
	var wg sync.WaitGroup
	for i := range flows {
		ws := &workerStats{buckets: map[int]*bucket{}, statuses: map[int]int{}, errSample: map[string]int{}}
		stats[i] = ws
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil && (dur <= 0 || time.Since(start) < dur) {
				n := int(atomic.AddInt64(&next, 1))
				if cfg.TotalRequests > 0 && n > cfg.TotalRequests {
					return
				}
				began := time.Now()
				err := flows[i](ctx, i+1, n, report)
				if ctx.Err() != nil {
					return // a cancelled pass is not counted
				}
				ms := float64(time.Since(began).Microseconds()) / 1000
				sec := int(time.Since(start) / time.Second)
				b := ws.buckets[sec]
				if b == nil {
					b = &bucket{}
					ws.buckets[sec] = b
				}
				b.count++
				b.sumMs += ms
				ws.latencies = append(ws.latencies, ms)
				atomic.AddInt64(&sumMicros, int64(ms*1000))
				if err != nil {
					b.errors++
					ws.errSample[truncate(err.Error(), 160)]++
					atomic.AddInt64(&failed, 1)
				} else {
					atomic.AddInt64(&success, 1)
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	ticker := time.NewTicker(flushEvery)
	defer ticker.Stop()
	for tick, running := 0, true; running; {
		select {
		case <-done:
			running = false
		case <-ticker.C:
			flush()
			if tick++; tick%5 == 0 && progress != nil {
				progress(snapshot(start, &success, &failed, &sumMicros))
			}
		}
	}
	flush()

	res := aggregate(stats, time.Since(start))
	res.Success, res.Errors = int(success), int(failed)
	res.StatusCodes = codes
	for i := 0; i < len(steps)+64 && len(res.Steps) < len(steps); i++ {
		a := steps[i]
		if a == nil {
			continue
		}
		res.Steps = append(res.Steps, a.result())
	}
	res.Cancelled = ctx.Err() != nil
	if res.Total == 0 && !res.Cancelled {
		return res, errors.New("no requests completed")
	}
	return res, nil
}
