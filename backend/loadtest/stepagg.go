package loadtest

import (
	"sort"

	"volley/backend/models"
)

type stepAgg struct {
	name   string
	ms     []float64
	errors int
}

func (a *stepAgg) result() models.LoadStep {
	sort.Float64s(a.ms)
	sum := 0.0
	for _, v := range a.ms {
		sum += v
	}
	out := models.LoadStep{Name: a.name, Count: len(a.ms), Errors: a.errors}
	if len(a.ms) > 0 {
		out.AvgMs = round(sum/float64(len(a.ms)), 2)
		out.P95Ms = round(percentile(a.ms, 95), 2)
	}
	return out
}
