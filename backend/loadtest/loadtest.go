// Package loadtest fires one prepared request repeatedly from many workers
// and reports throughput, latency percentiles and error counts. This is a
// simple load generator for sanity checks, not a replacement for dedicated
// tools. Dynamic variables such as {{$guid}} are resolved once, before the
// test starts.
package loadtest

import (
	"context"
	"errors"
	"math"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"volley/backend/httpengine"
	"volley/backend/models"
)

const (
	maxConcurrency = 500
	defaultSeconds = 10
)

type bucket struct {
	count  int
	errors int
	sumMs  float64
}

type workerStats struct {
	latencies []float64
	buckets   map[int]*bucket
	statuses  map[int]int
	errSample map[string]int
	bytes     int64
}

// Run executes the load test. progress is called about once per second and
// may be nil.
func Run(ctx context.Context, spec httpengine.Spec, opts httpengine.Options, cfg models.LoadConfig, progress func(models.LoadProgress)) (models.LoadResult, error) {
	conc := cfg.Concurrency
	if conc < 1 {
		conc = 1
	}
	if conc > maxConcurrency {
		conc = maxConcurrency
	}
	dur := time.Duration(cfg.DurationSec) * time.Second
	if dur <= 0 && cfg.TotalRequests <= 0 {
		dur = defaultSeconds * time.Second
	}
	opts.DiscardBody = true
	opts.Jar = nil
	eng, err := httpengine.New(opts)
	if err != nil {
		return models.LoadResult{}, err
	}
	defer eng.Close()

	var sent, success, failed int64
	var sumMicros int64
	start := time.Now()
	deadline := time.Time{}
	if dur > 0 {
		deadline = start.Add(dur)
	}
	total := int64(cfg.TotalRequests)

	stats := make([]*workerStats, conc)
	var wg sync.WaitGroup
	for i := 0; i < conc; i++ {
		ws := &workerStats{buckets: map[int]*bucket{}, statuses: map[int]int{}, errSample: map[string]int{}}
		stats[i] = ws
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				if !deadline.IsZero() && !time.Now().Before(deadline) {
					return
				}
				if total > 0 && atomic.AddInt64(&sent, 1) > total {
					return
				}
				if total <= 0 {
					atomic.AddInt64(&sent, 1)
				}
				resp := eng.Do(ctx, spec)
				if resp.Cancelled {
					return
				}
				ms := resp.Timing.Total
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
				ws.bytes += resp.Size
				if resp.Error != "" {
					ws.errSample[truncate(resp.Error, 120)]++
					b.errors++
					atomic.AddInt64(&failed, 1)
					continue
				}
				ws.statuses[resp.Status]++
				if resp.Status >= 400 {
					b.errors++
					atomic.AddInt64(&failed, 1)
				} else {
					atomic.AddInt64(&success, 1)
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
wait:
	for {
		select {
		case <-done:
			break wait
		case <-ticker.C:
			if progress != nil {
				progress(snapshot(start, &success, &failed, &sumMicros))
			}
		}
	}
	elapsed := time.Since(start)
	res := aggregate(stats, elapsed)
	res.Cancelled = ctx.Err() != nil
	if res.Total == 0 && !res.Cancelled {
		return res, errors.New("no requests completed")
	}
	return res, nil
}

func snapshot(start time.Time, success, failed, sumMicros *int64) models.LoadProgress {
	s, f := atomic.LoadInt64(success), atomic.LoadInt64(failed)
	n := s + f
	el := time.Since(start).Seconds()
	p := models.LoadProgress{ElapsedSec: round(el, 1), Sent: int(n), Success: int(s), Errors: int(f)}
	if el > 0 {
		p.RPS = round(float64(n)/el, 1)
	}
	if n > 0 {
		p.AvgMs = round(float64(atomic.LoadInt64(sumMicros))/1000/float64(n), 2)
	}
	return p
}

func aggregate(stats []*workerStats, elapsed time.Duration) models.LoadResult {
	res := models.LoadResult{
		StatusCodes:  map[string]int{},
		ErrorSamples: map[string]int{},
		Series:       []models.LoadSecond{},
		DurationSec:  round(elapsed.Seconds(), 2),
	}
	var all []float64
	buckets := map[int]*bucket{}
	maxSec := -1
	for _, ws := range stats {
		all = append(all, ws.latencies...)
		res.BytesTotal += ws.bytes
		for code, n := range ws.statuses {
			res.StatusCodes[strconv.Itoa(code)] += n
			if code >= 400 {
				res.Errors += n
			} else {
				res.Success += n
			}
		}
		for msg, n := range ws.errSample {
			res.ErrorSamples[msg] += n
			res.Errors += n
		}
		for sec, b := range ws.buckets {
			m := buckets[sec]
			if m == nil {
				m = &bucket{}
				buckets[sec] = m
			}
			m.count += b.count
			m.errors += b.errors
			m.sumMs += b.sumMs
			if sec > maxSec {
				maxSec = sec
			}
		}
	}
	res.Total = len(all)
	for sec := 0; sec <= maxSec; sec++ {
		pt := models.LoadSecond{Second: sec}
		if b := buckets[sec]; b != nil {
			pt.Count, pt.Errors = b.count, b.errors
			if b.count > 0 {
				pt.AvgMs = round(b.sumMs/float64(b.count), 2)
			}
		}
		res.Series = append(res.Series, pt)
	}
	if len(all) == 0 {
		return res
	}
	sort.Float64s(all)
	sum := 0.0
	for _, v := range all {
		sum += v
	}
	res.MinMs, res.MaxMs = round(all[0], 2), round(all[len(all)-1], 2)
	res.AvgMs = round(sum/float64(len(all)), 2)
	res.P50Ms = round(percentile(all, 50), 2)
	res.P90Ms = round(percentile(all, 90), 2)
	res.P95Ms = round(percentile(all, 95), 2)
	res.P99Ms = round(percentile(all, 99), 2)
	if elapsed > 0 {
		res.RPS = round(float64(len(all))/elapsed.Seconds(), 1)
	}
	return res
}

// percentile uses the nearest-rank method on a sorted slice.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p / 100 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}

func round(v float64, places int) float64 {
	pow := math.Pow(10, float64(places))
	return math.Round(v*pow) / pow
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
