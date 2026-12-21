package api

import (
	"context"
	"errors"
	"time"

	"volley/backend/executor"
	"volley/backend/loadtest"
	"volley/backend/models"
	"volley/backend/protocols"
	"volley/backend/runner"
)

// ---- Runner and load test -------------------------------------------------

// RunCollection runs every request under a collection, folder or request in
// order. Progress is emitted as "runner:progress" events.
func (s *Service) RunCollection(cfg models.RunConfig, runID string) (models.RunSummary, error) {
	flat, err := s.stores().cols.Flatten(cfg.Path)
	if err != nil {
		return models.RunSummary{}, err
	}
	if len(flat) == 0 {
		return models.RunSummary{}, errors.New("there are no requests to run here")
	}
	items := make([]runner.Item, 0, len(flat))
	for _, it := range flat {
		items = append(items, runner.Item{Path: it.Path, Request: it.Request})
	}
	ctx, done := s.register(runID)
	defer done()
	exec := func(ctx context.Context, req models.Request, path string) *models.Response {
		return s.execute(ctx, req, path, false)
	}
	sum := runner.Run(ctx, items, cfg, exec, func(r models.RunResult) { s.emit("runner:progress", r) })
	return sum, nil
}

// RunLoadTest fires one request repeatedly from several workers. Scripts,
// assertions and captures are ignored. Progress is emitted as
// "loadtest:progress" events about once per second.
func (s *Service) RunLoadTest(cfg models.LoadConfig, runID string) (models.LoadResult, error) {
	var req models.Request
	path := cfg.Path
	switch {
	case path != "":
		r, err := s.stores().cols.GetRequest(path)
		if err != nil {
			return models.LoadResult{}, err
		}
		req = r
	case cfg.Request != nil:
		req = *cfg.Request
	default:
		return models.LoadResult{}, errors.New("choose a request to load test")
	}
	req.PreScript, req.PostScript = "", ""
	req.Assertions, req.Captures = nil, nil
	ctx, done := s.register(runID)
	defer done()
	prep, err := executor.Prepare(ctx, req, s.input(path))
	if err != nil {
		return models.LoadResult{}, err
	}
	return loadtest.Run(ctx, prep.Spec, prep.Opts, cfg, func(p models.LoadProgress) {
		s.emit("loadtest:progress", p)
	})
}

// ---- Mock server ------------------------------------------------------------

// GetMockConfig returns the mock server configuration.
func (s *Service) GetMockConfig() models.MockConfig { return s.stores().mock.Config() }

// SaveMockConfig stores the mock server configuration.
func (s *Service) SaveMockConfig(cfg models.MockConfig) error { return s.stores().mock.SaveConfig(cfg) }

// StartMock starts the mock server.
func (s *Service) StartMock() models.MockStatus { return s.stores().mock.Start() }

// StopMock stops the mock server.
func (s *Service) StopMock() models.MockStatus { return s.stores().mock.Stop() }

// GetMockStatus reports whether the mock server is running.
func (s *Service) GetMockStatus() models.MockStatus { return s.stores().mock.Status() }

// GetMockLogs returns the recent requests the mock server received.
func (s *Service) GetMockLogs() []models.MockLog { return s.stores().mock.Logs() }

// ClearMockLogs empties the mock request log.
func (s *Service) ClearMockLogs() { s.stores().mock.ClearLogs() }

// ---- WebSocket and SSE ------------------------------------------------------

// prepareStream resolves variables, headers and auth for a streaming request.
func (s *Service) prepareStream(req models.Request, path string) (protocols.Spec, error) {
	req.PreScript, req.PostScript = "", ""
	req.Body = models.Body{Mode: models.BodyNone}
	req.Method = "GET"
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	prep, err := executor.Prepare(ctx, req, s.input(path))
	if err != nil {
		return protocols.Spec{}, err
	}
	return protocols.Spec{URL: prep.Spec.URL, Headers: prep.Spec.Headers, Opts: prep.Opts}, nil
}

// WSConnect opens a WebSocket session identified by id. It returns quickly;
// state changes arrive as "stream:event" events.
func (s *Service) WSConnect(id string, req models.Request, path string) error {
	spec, err := s.prepareStream(req, path)
	if err != nil {
		return err
	}
	return s.hub.WSConnect(id, spec)
}

// WSSend sends a message on a WebSocket session. For binary messages the text
// is hex (optionally 0x prefixed) or base64.
func (s *Service) WSSend(id, message string, binary bool) error {
	return s.hub.WSSend(id, message, binary)
}

// WSClose closes a WebSocket session.
func (s *Service) WSClose(id string) { s.hub.WSClose(id) }

// SSEConnect opens a Server-Sent Events session identified by id.
func (s *Service) SSEConnect(id string, req models.Request, path string) error {
	spec, err := s.prepareStream(req, path)
	if err != nil {
		return err
	}
	return s.hub.SSEConnect(id, spec)
}

// SSEClose closes a Server-Sent Events session.
func (s *Service) SSEClose(id string) { s.hub.SSEClose(id) }
