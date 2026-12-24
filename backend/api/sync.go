package api

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"volley/backend/cloud"
	"volley/backend/models"
)

// syncSource adapts the local history and remote runs to cloud.Source.
type syncSource struct{ s *Service }

const (
	kindHistory   = "history"
	kindRemoteRun = "remote_run"
)

// sensitiveHeader names are never uploaded.
var sensitiveHeader = map[string]bool{
	"authorization": true, "proxy-authorization": true, "cookie": true, "set-cookie": true,
	"x-api-key": true, "x-auth-token": true, "x-csrf-token": true,
}

// scrub removes credentials from a request before it leaves the computer:
// the auth settings, secret rows and well known credential headers.
func scrub(r models.Request) models.Request {
	r.Auth = models.Auth{}
	clean := func(rows []models.KeyValue) []models.KeyValue {
		out := make([]models.KeyValue, 0, len(rows))
		for _, kv := range rows {
			if kv.Secret || sensitiveHeader[strings.ToLower(kv.Key)] {
				kv.Value = ""
			}
			out = append(out, kv)
		}
		return out
	}
	r.Headers = clean(r.Headers)
	r.Params = clean(r.Params)
	r.PreScript, r.PostScript = "", ""
	return r
}

func (src syncSource) Export(since int64) ([]cloud.Item, error) {
	items := []cloud.Item{}
	for _, e := range src.s.history.Since(since) {
		e.Request = scrub(e.Request)
		b, err := json.Marshal(e)
		if err != nil {
			continue
		}
		items = append(items, cloud.Item{Kind: kindHistory, ID: e.ID, UpdatedAt: e.Timestamp, Payload: b})
	}
	for _, r := range src.s.remote.Since(since) {
		b, err := json.Marshal(r)
		if err != nil {
			continue
		}
		items = append(items, cloud.Item{Kind: kindRemoteRun, ID: r.ID, UpdatedAt: r.UpdatedAt, Payload: b})
	}
	return items, nil
}

func (src syncSource) Import(items []cloud.Item) (int, error) {
	var hist []models.HistoryEntry
	var runs []models.RemoteRun
	for _, it := range items {
		if it.Deleted {
			continue
		}
		switch it.Kind {
		case kindHistory:
			var e models.HistoryEntry
			if json.Unmarshal(it.Payload, &e) == nil && e.ID != "" {
				e.Request.Normalize()
				hist = append(hist, e)
			}
		case kindRemoteRun:
			var r models.RemoteRun
			if json.Unmarshal(it.Payload, &r) == nil && r.ID != "" {
				runs = append(runs, r)
			}
		}
	}
	n1, err := src.s.history.Merge(hist)
	if err != nil {
		return n1, err
	}
	n2, err := src.s.remote.Merge(runs)
	return n1 + n2, err
}

// SyncNow pushes local changes to the Volley cloud and pulls changes made on
// other computers. It does nothing unless an account is linked and sync is on.
func (s *Service) SyncNow() (models.SyncResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	res, err := s.cloud.Sync(ctx, syncSource{s})
	if err == nil && !res.Disabled && res.Pulled > 0 {
		s.emit("cloud:synced", res)
	}
	return res, err
}

// SetSyncEnabled switches background sync on or off.
func (s *Service) SetSyncEnabled(on bool) error { return s.cloud.SetSyncEnabled(on) }

// syncLoop syncs every ten minutes while the app is open. Failures are
// ignored here: the user sees them when pressing Sync now.
func (s *Service) syncLoop() {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-s.stopSync:
			return
		case <-t.C:
			if s.cloud.Linked() {
				_, _ = s.SyncNow()
			}
		}
	}
}
