package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"strings"

	"volley/backend/executor"
	"volley/backend/httpengine"
	"volley/backend/loadtest"
	"volley/backend/models"
)

const previewBytes = 4 << 10

// userJar is emptied before each pass, so every pass is a fresh visitor.
type userJar struct{ http.CookieJar }

func (j *userJar) reset() { j.CookieJar, _ = cookiejar.New(nil) }

func preview(s string) string {
	if len(s) <= previewBytes {
		return s
	}
	return strings.ToValidUTF8(s[:previewBytes], "") + "\n… (shortened)"
}

// RunLoadFlow load tests a list of requests run in order. Scripts,
// assertions and captures run on every step. Variables they set last for that
// pass only and are never saved to the environment. Each step is reported in
// "loadtest:steps" events.
func (s *Service) RunLoadFlow(cfg models.LoadConfig, runID string) (models.LoadResult, error) {
	if len(cfg.Steps) == 0 {
		return models.LoadResult{}, errors.New("add at least one step")
	}
	ctx, done := s.register(runID)
	defer done()
	base := s.input("")

	newUser := func(int) (loadtest.Flow, func(), error) {
		jar := &userJar{}
		jar.reset()
		engines := make([]*httpengine.Engine, len(cfg.Steps))
		closeAll := func() {
			for _, e := range engines {
				if e != nil {
					e.Close()
				}
			}
		}
		for i, step := range cfg.Steps {
			opts := httpengine.OptionsFromSettings(base.Settings, step.Settings, nil)
			opts.Jar = jar
			opts.MaxBodyBytes = 1 << 20
			eng, err := httpengine.New(opts)
			if err != nil {
				closeAll()
				return nil, nil, err
			}
			engines[i] = eng
		}
		flow := func(ctx context.Context, user, iteration int, report func(models.StepOutcome)) error {
			jar.reset()
			vars := map[string]string{"user": fmt.Sprint(user), "iteration": fmt.Sprint(iteration)}
			for i, step := range cfg.Steps {
				in := base
				in.Overrides = vars
				o := models.StepOutcome{Iteration: iteration, User: user, Step: i, Name: step.Name, Method: step.Method, URL: step.URL, Logs: []string{}}
				var resp *models.Response
				prep, err := executor.Prepare(ctx, step, in)
				switch {
				case err != nil:
					o.Error = err.Error()
					o.Logs = prep.Logs
				case len(prep.Resolver.Missing()) > 0:
					o.Error = "no value for {{" + strings.Join(prep.Resolver.Missing(), "}}, {{") + "}}"
					o.Logs = prep.Logs
				default:
					o.Method, o.URL, o.RequestBody = prep.Spec.Method, prep.Spec.URL, preview(string(prep.Spec.Body))
					resp = executor.Send(ctx, engines[i], prep, in)
					if resp.Cancelled {
						return ctx.Err()
					}
					o.Status, o.Ms, o.Error, o.Logs = resp.Status, resp.Timing.Total, resp.Error, resp.Logs
					if resp.BodyEncoding == "text" {
						o.ResponseBody = preview(resp.Body)
					}
					for k, v := range resp.EnvUpdates {
						vars[k] = v
					}
					for _, t := range resp.Tests {
						if !t.Passed && o.Error == "" {
							o.Error = t.Name + ": " + t.Message
						}
					}
					if o.Error == "" && resp.Status >= 400 {
						o.Error = fmt.Sprintf("returned %d", resp.Status)
					}
				}
				o.OK = o.Error == ""
				report(o)
				if !o.OK {
					return fmt.Errorf("step %d (%s): %s", i+1, step.Name, o.Error)
				}
			}
			return nil
		}
		return flow, closeAll, nil
	}

	return loadtest.RunFlow(ctx, cfg, newUser,
		func(p models.LoadProgress) { s.emit("loadtest:progress", p) },
		func(o []models.StepOutcome) { s.emit("loadtest:steps", o) })
}
