package api

import (
	"context"

	"volley/backend/mirror"
)

// Port mirror. The history lives in memory only and is gone when Volley closes.

// StartMirror listens on a local port and forwards to the target.
func (s *Service) StartMirror(c mirror.Config) (mirror.Status, error) {
	st, err := s.mirror.Start(c)
	s.emit("mirror:status", s.mirror.Status())
	return st, err
}

// StopMirror releases the port.
func (s *Service) StopMirror() mirror.Status {
	st := s.mirror.Stop()
	s.emit("mirror:status", st)
	return st
}

// MirrorStatus reports whether the mirror is listening.
func (s *Service) MirrorStatus() mirror.Status { return s.mirror.Status() }

// MirrorEntries lists the captured requests without headers or bodies.
func (s *Service) MirrorEntries() []mirror.Entry { return s.mirror.Entries() }

// MirrorEntry returns one captured exchange in full.
func (s *Service) MirrorEntry(id int) (mirror.Entry, error) { return s.mirror.Entry(id) }

// ReplayMirrorEntry sends a captured request to the service again.
func (s *Service) ReplayMirrorEntry(id int) (mirror.Entry, error) {
	return s.mirror.Replay(context.Background(), id, nil)
}

// ReplayEditedMirrorEntry replays a captured request with the user's changes.
func (s *Service) ReplayEditedMirrorEntry(id int, edit mirror.Edit) (mirror.Entry, error) {
	return s.mirror.Replay(context.Background(), id, &edit)
}

// ClearMirror empties the captured history.
func (s *Service) ClearMirror() { s.mirror.Clear() }
