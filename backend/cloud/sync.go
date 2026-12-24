package cloud

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"volley/backend/models"
)

// Item is one synced record. Payload is opaque JSON owned by the Kind.
type Item struct {
	Kind      string          `json:"kind"` // history or remote_run
	ID        string          `json:"id"`
	UpdatedAt int64           `json:"updatedAt"` // unix ms
	Deleted   bool            `json:"deleted,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

// Source is the local data being synced.
type Source interface {
	// Export returns the items changed after since (unix ms).
	Export(since int64) ([]Item, error)
	// Import stores items from the cloud and returns how many were new.
	Import(items []Item) (int, error)
}

const (
	pushBatch   = 100
	maxItemSize = 256 << 10
)

// SetSyncEnabled turns background sync on or off.
func (c *Client) SetSyncEnabled(on bool) error {
	return c.cfg.update(func(s *state) { s.SyncEnabled = on })
}

// Sync pushes local changes and pulls changes made elsewhere. Conflicts are
// settled by the newest UpdatedAt. It does nothing unless an account is linked
// and sync is enabled.
func (c *Client) Sync(ctx context.Context, src Source) (models.SyncResult, error) {
	s := c.cfg.get()
	res := models.SyncResult{At: time.Now().UnixMilli()}
	if s.Token == "" || !s.SyncEnabled {
		res.Disabled = true
		return res, nil
	}
	items, err := src.Export(s.LastSync)
	if err != nil {
		return res, err
	}
	kept := items[:0]
	for _, it := range items {
		if len(it.Payload) <= maxItemSize {
			kept = append(kept, it)
		}
	}
	for i := 0; i < len(kept); i += pushBatch {
		end := i + pushBatch
		if end > len(kept) {
			end = len(kept)
		}
		var out struct {
			Accepted int  `json:"accepted"`
			Capped   bool `json:"capped"`
		}
		if err := c.request(ctx, http.MethodPost, "/api/sync/push", map[string]any{"items": kept[i:end]}, &out, true); err != nil {
			return res, friendlySyncErr(err)
		}
		res.Pushed += out.Accepted
		if out.Capped {
			res.Capped = true
			break
		}
	}
	var pull struct {
		Items []Item `json:"items"`
		Now   int64  `json:"now"`
	}
	if err := c.request(ctx, http.MethodGet, "/api/sync/pull?since="+strconv.FormatInt(s.LastSync, 10), nil, &pull, true); err != nil {
		return res, friendlySyncErr(err)
	}
	if len(pull.Items) > 0 {
		n, err := src.Import(pull.Items)
		if err != nil {
			return res, err
		}
		res.Pulled = n
	}
	if pull.Now > 0 {
		res.At = pull.Now
	}
	err = c.cfg.update(func(s *state) { s.LastSync = res.At })
	return res, err
}

func friendlySyncErr(err error) error {
	var ae *apiError
	if errors.As(err, &ae) && ae.Status == http.StatusForbidden {
		return errors.New(ae.Msg)
	}
	return err
}
