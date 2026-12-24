package api

import (
	"context"
	"errors"
	"time"

	"volley/backend/cloud"
	"volley/backend/executor"
	"volley/backend/models"
	"volley/backend/tunnel"
)

// ---- Account ---------------------------------------------------------------

// CloudStatus returns the account link and plan. With refresh it asks the
// server for the live plan and falls back to the saved one when offline.
func (s *Service) CloudStatus(refresh bool) models.CloudStatus {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return s.cloud.Status(ctx, refresh)
}

// CloudGetSettings returns the account endpoints and sync switch.
func (s *Service) CloudGetSettings() models.CloudSettings { return s.cloud.Settings() }

// CloudSaveSettings stores new endpoints. Empty values restore the defaults.
func (s *Service) CloudSaveSettings(in models.CloudSettings) (models.CloudSettings, error) {
	return s.cloud.SaveSettings(in)
}

// CloudLinkStart opens the approval page in the browser and waits for the user
// in the background. The UI hears about the result through the cloud:linked
// event, whose payload is an empty string on success or the error text.
func (s *Service) CloudLinkStart() (models.LinkSession, error) {
	return s.cloud.StartLink(context.Background(), s.opts.OpenURL, func(err error) {
		msg := ""
		if err != nil {
			msg = err.Error()
		}
		s.emit("cloud:linked", msg)
	})
}

// CloudLinkCancel stops a link that is waiting for approval.
func (s *Service) CloudLinkCancel() { s.cloud.CancelLink() }

// CloudUnlink forgets the account on this computer and stops the tunnel.
func (s *Service) CloudUnlink() error {
	s.TunnelStop()
	return s.cloud.Unlink(context.Background())
}

// CloudRegions lists the regions the account can use for remote tests.
func (s *Service) CloudRegions() ([]models.Region, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return s.cloud.Regions(ctx)
}

// ---- Tunnel ----------------------------------------------------------------

const tunnelLogCap = 300

// TunnelStart opens a tunnel to a port on this computer.
func (s *Service) TunnelStart(cfg models.TunnelConfig) (models.TunnelStatus, error) {
	s.tunMu.Lock()
	defer s.tunMu.Unlock()
	if s.tun != nil {
		s.tun.Stop()
		s.tun = nil
	}
	c := tunnel.New(tunnel.Config{
		RelayURL: s.cloud.RelayURL(), Token: s.cloud.Token(), Name: cfg.Name, Port: cfg.Port,
		Rules: cfg.Rules, Version: s.opts.Version,
	}, tunnel.Callbacks{
		OnStatus: func(st models.TunnelStatus) { s.emit("tunnel:status", st) },
		OnLog: func(l models.TunnelLog) {
			s.tunMu.Lock()
			s.tunLogs = append(s.tunLogs, l)
			if len(s.tunLogs) > tunnelLogCap {
				s.tunLogs = s.tunLogs[len(s.tunLogs)-tunnelLogCap:]
			}
			s.tunMu.Unlock()
			s.emit("tunnel:log", l)
		},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := c.Start(ctx); err != nil {
		return c.Status(), err
	}
	s.tun = c
	return c.Status(), nil
}

// TunnelStop closes the tunnel.
func (s *Service) TunnelStop() models.TunnelStatus {
	s.tunMu.Lock()
	defer s.tunMu.Unlock()
	if s.tun != nil {
		s.tun.Stop()
		st := s.tun.Status()
		s.tun = nil
		return st
	}
	return models.TunnelStatus{State: tunnel.StateIdle}
}

// TunnelStatus returns the current tunnel state.
func (s *Service) TunnelStatus() models.TunnelStatus {
	s.tunMu.Lock()
	defer s.tunMu.Unlock()
	if s.tun == nil {
		return models.TunnelStatus{State: tunnel.StateIdle}
	}
	return s.tun.Status()
}

// TunnelUpdateRules applies new rules to a running tunnel without a restart.
func (s *Service) TunnelUpdateRules(r models.TunnelRules) error {
	s.tunMu.Lock()
	defer s.tunMu.Unlock()
	if s.tun == nil {
		return errors.New("the tunnel is not running")
	}
	return s.tun.UpdateRules(r)
}

// TunnelLogs returns the recent requests that crossed the tunnel.
func (s *Service) TunnelLogs() []models.TunnelLog {
	s.tunMu.Lock()
	defer s.tunMu.Unlock()
	out := make([]models.TunnelLog, len(s.tunLogs))
	copy(out, s.tunLogs)
	return out
}

// TunnelClearLogs empties the log.
func (s *Service) TunnelClearLogs() {
	s.tunMu.Lock()
	s.tunLogs = nil
	s.tunMu.Unlock()
}

// ---- Remote runs -----------------------------------------------------------

// RemoteRun sends a request from the chosen regions. The request is prepared
// here (variables, auth, scripts) and the workers only send the result.
func (s *Service) RemoteRun(req models.Request, path string, cfg models.RemoteRunConfig, runID string) (models.RemoteRun, error) {
	req.Normalize()
	ctx, done := s.register(runID)
	defer done()
	in := s.input(path)
	prep, err := executor.Prepare(ctx, req, in)
	if err != nil {
		return models.RemoteRun{}, err
	}
	results, err := s.cloud.RemoteRun(ctx, prep.Spec, cloud.RemoteOptions{
		TimeoutMs: int(prep.Opts.Timeout / time.Millisecond), FollowRedirects: prep.Opts.FollowRedirects, VerifyTLS: prep.Opts.VerifyTLS,
	}, cfg)
	if err != nil {
		return models.RemoteRun{}, err
	}
	run := models.RemoteRun{Method: prep.Spec.Method, URL: prep.Spec.URL, Results: results}
	saved, serr := s.remote.Add(run)
	if serr != nil {
		return run, nil // still show the result when saving fails
	}
	return saved, nil
}

// RemoteRuns lists saved remote tests, newest first.
func (s *Service) RemoteRuns() []models.RemoteRun { return s.remote.List() }

// DeleteRemoteRun removes one saved remote test.
func (s *Service) DeleteRemoteRun(id string) error { return s.remote.Delete(id) }
