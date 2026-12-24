// Package remoteruns keeps the results of tests run from remote regions in a
// capped list in the config folder, so they can be reopened offline and synced
// to the Volley cloud.
package remoteruns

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

// Limit is how many runs are kept locally.
const Limit = 100

// Store is a thread safe list of remote runs, newest first.
type Store struct {
	mu    sync.Mutex
	path  string
	items []models.RemoteRun
}

// Open loads dir/remote-runs.json.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "remote-runs.json")}
	if fsutil.Exists(s.path) {
		_ = fsutil.ReadJSON(s.path, &s.items)
	}
	if s.items == nil {
		s.items = []models.RemoteRun{}
	}
	return s, nil
}

// Add records a run at the top of the list.
func (s *Store) Add(r models.RemoteRun) (models.RemoteRun, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	if r.ID == "" {
		r.ID = ids.New()
	}
	if r.Time == 0 {
		r.Time = now
	}
	r.UpdatedAt = now
	s.items = append([]models.RemoteRun{r}, s.items...)
	s.trim()
	return r, fsutil.WriteJSON(s.path, s.items)
}

// List returns a copy, newest first.
func (s *Store) List() []models.RemoteRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]models.RemoteRun, len(s.items))
	copy(out, s.items)
	return out
}

// Since returns the runs updated after ts (unix ms).
func (s *Store) Since(ts int64) []models.RemoteRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []models.RemoteRun{}
	for _, r := range s.items {
		if r.UpdatedAt > ts {
			out = append(out, r)
		}
	}
	return out
}

// Delete removes one run.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.items[:0]
	for _, r := range s.items {
		if r.ID != id {
			kept = append(kept, r)
		}
	}
	s.items = kept
	return fsutil.WriteJSON(s.path, s.items)
}

// Merge adds runs from the cloud that are new here, or newer than the local
// copy, and returns how many changed.
func (s *Store) Merge(runs []models.RemoteRun) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := make(map[string]int, len(s.items))
	for i, r := range s.items {
		idx[r.ID] = i
	}
	changed := 0
	for _, r := range runs {
		if r.ID == "" {
			continue
		}
		if i, ok := idx[r.ID]; ok {
			if r.UpdatedAt > s.items[i].UpdatedAt {
				s.items[i] = r
				changed++
			}
			continue
		}
		idx[r.ID] = len(s.items)
		s.items = append(s.items, r)
		changed++
	}
	if changed == 0 {
		return 0, nil
	}
	sort.SliceStable(s.items, func(i, j int) bool { return s.items[i].Time > s.items[j].Time })
	s.trim()
	return changed, fsutil.WriteJSON(s.path, s.items)
}

func (s *Store) trim() {
	if len(s.items) > Limit {
		s.items = s.items[:Limit]
	}
}
