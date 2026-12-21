// Package settings persists the global application settings as JSON in the
// per-user config directory.
package settings

import (
	"os"
	"path/filepath"
	"sync"

	"volley/backend/fsutil"
	"volley/backend/models"
)

// Store is a thread safe settings file.
type Store struct {
	mu               sync.Mutex
	path             string
	defaultWorkspace string
	cur              models.Settings
}

// Open loads settings from dir/settings.json, falling back to defaults.
// Fields missing from the file keep their default value.
func Open(dir, defaultWorkspace string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "settings.json"), defaultWorkspace: defaultWorkspace}
	s.cur = models.DefaultSettings(defaultWorkspace)
	if fsutil.Exists(s.path) {
		if err := fsutil.ReadJSON(s.path, &s.cur); err != nil {
			s.cur = models.DefaultSettings(defaultWorkspace)
		}
	}
	s.cur = sanitize(s.cur, defaultWorkspace)
	return s, nil
}

// Get returns a copy of the current settings.
func (s *Store) Get() models.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cur
}

// Save validates, stores and persists new settings and returns the stored
// (sanitized) value.
func (s *Store) Save(in models.Settings) (models.Settings, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := sanitize(in, s.defaultWorkspace)
	if err := fsutil.WriteJSON(s.path, next); err != nil {
		return s.cur, err
	}
	s.cur = next
	return next, nil
}

// SetActiveEnvironment updates only the active environment id.
func (s *Store) SetActiveEnvironment(id string) error {
	s.mu.Lock()
	next := s.cur
	next.ActiveEnvironment = id
	s.mu.Unlock()
	_, err := s.Save(next)
	return err
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func sanitize(in models.Settings, defaultWorkspace string) models.Settings {
	def := models.DefaultSettings(defaultWorkspace)
	switch in.Theme {
	case "system", "light", "dark":
	default:
		in.Theme = def.Theme
	}
	switch in.Proxy.Mode {
	case "none", "system", "custom":
	default:
		in.Proxy.Mode = def.Proxy.Mode
	}
	if in.TimeoutMs < 0 {
		in.TimeoutMs = def.TimeoutMs
	}
	in.TimeoutMs = clamp(in.TimeoutMs, 0, 3_600_000)
	in.MaxRedirects = clamp(in.MaxRedirects, 0, 50)
	in.MaxResponseMB = clamp(in.MaxResponseMB, 1, 2048)
	in.HistoryLimit = clamp(in.HistoryLimit, 0, 5000)
	in.FontSize = clamp(in.FontSize, 10, 22)
	if in.WorkspaceDir == "" {
		in.WorkspaceDir = def.WorkspaceDir
	}
	if in.UserAgent == "" {
		in.UserAgent = def.UserAgent
	}
	return in
}
