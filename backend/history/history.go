// Package history keeps a capped list of sent requests (newest first) in the
// per-user config directory. Response bodies are never stored.
package history

import (
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"volley/backend/fsutil"
	"volley/backend/internal/ids"
	"volley/backend/models"
)

// Store is a thread safe history file.
type Store struct {
	mu    sync.Mutex
	path  string
	limit int
	items []models.HistoryEntry
}

// Open loads dir/history.json.
func Open(dir string, limit int) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "history.json"), limit: limit}
	if fsutil.Exists(s.path) {
		_ = fsutil.ReadJSON(s.path, &s.items)
	}
	if s.items == nil {
		s.items = []models.HistoryEntry{}
	}
	s.trim()
	return s, nil
}

// SetLimit changes the cap and trims immediately.
func (s *Store) SetLimit(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limit = n
	s.trim()
	_ = fsutil.WriteJSON(s.path, s.items)
}

// Add records an entry at the top of the list.
func (s *Store) Add(e models.HistoryEntry) (models.HistoryEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.limit <= 0 {
		return e, nil
	}
	if e.ID == "" {
		e.ID = ids.New()
	}
	if e.Timestamp == 0 {
		e.Timestamp = time.Now().UnixMilli()
	}
	s.items = append([]models.HistoryEntry{e}, s.items...)
	s.trim()
	return e, fsutil.WriteJSON(s.path, s.items)
}

// List returns a copy of all entries, newest first.
func (s *Store) List() []models.HistoryEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.HistoryEntry, len(s.items))
	copy(out, s.items)
	return out
}

// Delete removes one entry.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.items[:0]
	for _, e := range s.items {
		if e.ID != id {
			kept = append(kept, e)
		}
	}
	s.items = kept
	return fsutil.WriteJSON(s.path, s.items)
}

// Clear removes everything.
func (s *Store) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = []models.HistoryEntry{}
	return fsutil.WriteJSON(s.path, s.items)
}

func (s *Store) trim() {
	if s.limit >= 0 && len(s.items) > s.limit {
		s.items = s.items[:s.limit]
	}
}

// Since returns the entries recorded after ts (unix ms), newest first.
func (s *Store) Since(ts int64) []models.HistoryEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []models.HistoryEntry{}
	for _, e := range s.items {
		if e.Timestamp > ts {
			out = append(out, e)
		}
	}
	return out
}

// Merge adds entries that are not in the list yet (matched by id), for
// example entries pulled from another computer. The list stays sorted newest
// first and capped. It returns how many entries were new.
func (s *Store) Merge(entries []models.HistoryEntry) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	have := make(map[string]bool, len(s.items))
	for _, e := range s.items {
		have[e.ID] = true
	}
	added := 0
	for _, e := range entries {
		if e.ID == "" || have[e.ID] {
			continue
		}
		have[e.ID] = true
		s.items = append(s.items, e)
		added++
	}
	if added == 0 {
		return 0, nil
	}
	sort.SliceStable(s.items, func(i, j int) bool { return s.items[i].Timestamp > s.items[j].Timestamp })
	s.trim()
	return added, fsutil.WriteJSON(s.path, s.items)
}
