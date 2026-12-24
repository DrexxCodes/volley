// Package cloud is the desktop side of the optional Volley account: linking
// this computer to an account, reading the plan, listing regions, running
// requests from remote workers and syncing data. Volley stays fully usable
// offline; nothing here runs until the user links an account.
package cloud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"volley/backend/models"
)

// Client talks to the Volley web app and the regional workers.
type Client struct {
	cfg     *configStore
	version string
	hc      *http.Client

	mu         sync.Mutex
	workerURLs map[string]string
	linkCancel context.CancelFunc
}

// New opens the cloud state kept in dir.
func New(dir, version string) (*Client, error) {
	cfg, err := openConfig(dir)
	if err != nil {
		return nil, err
	}
	return &Client{cfg: cfg, version: version, hc: &http.Client{Timeout: 20 * time.Second}, workerURLs: map[string]string{}}, nil
}

// Token returns the device token, empty when not linked.
func (c *Client) Token() string { return c.cfg.get().Token }

// Linked reports whether an account is linked.
func (c *Client) Linked() bool { return c.cfg.get().Token != "" }

// RelayURL is the tunnel relay agent endpoint.
func (c *Client) RelayURL() string { return c.cfg.get().RelayURL }

// Settings returns the editable endpoints and options.
func (c *Client) Settings() models.CloudSettings {
	s := c.cfg.get()
	return models.CloudSettings{BaseURL: s.BaseURL, RelayURL: s.RelayURL, SyncEnabled: s.SyncEnabled}
}

// SaveSettings stores new endpoints. Empty values restore the defaults.
func (c *Client) SaveSettings(in models.CloudSettings) (models.CloudSettings, error) {
	in.BaseURL = strings.TrimRight(strings.TrimSpace(in.BaseURL), "/")
	in.RelayURL = strings.TrimSpace(in.RelayURL)
	if in.BaseURL == "" {
		in.BaseURL = DefaultBaseURL
	}
	if in.RelayURL == "" {
		in.RelayURL = DefaultRelayURL
	}
	if !strings.HasPrefix(in.BaseURL, "https://") && !strings.HasPrefix(in.BaseURL, "http://") {
		return in, errors.New("the account address must start with https:// (or http:// for local development)")
	}
	if !strings.HasPrefix(in.RelayURL, "wss://") && !strings.HasPrefix(in.RelayURL, "ws://") {
		return in, errors.New("the relay address must start with wss:// (or ws:// for local development)")
	}
	err := c.cfg.update(func(s *state) {
		s.BaseURL, s.RelayURL, s.SyncEnabled = in.BaseURL, in.RelayURL, in.SyncEnabled
	})
	return in, err
}

// apiError is an error message from the server.
type apiError struct {
	Status int
	Msg    string
}

func (e *apiError) Error() string { return e.Msg }

// request sends JSON to the web app. With auth it adds the device token.
func (c *Client) request(ctx context.Context, method, path string, body, out any, auth bool) error {
	return c.requestTo(ctx, c.cfg.get().BaseURL+path, method, body, out, auth)
}

func (c *Client) requestTo(ctx context.Context, url, method string, body, out any, auth bool) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Volley/"+c.version)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		req.Header.Set("Authorization", "Bearer "+c.Token())
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if resp.StatusCode >= 400 {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		msg := e.Error
		if msg == "" {
			msg = fmt.Sprintf("the server answered HTTP %d", resp.StatusCode)
		}
		return &apiError{Status: resp.StatusCode, Msg: msg}
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Status returns the account state. With refresh it asks the server for the
// live plan; when the server cannot be reached the saved copy is returned and
// Offline is set, so the app keeps working.
func (c *Client) Status(ctx context.Context, refresh bool) models.CloudStatus {
	s := c.cfg.get()
	st := models.CloudStatus{
		Linked: s.Token != "", Email: s.Email, PlanSlug: s.PlanSlug, PlanName: s.PlanName, Limits: s.Limits,
		BaseURL: s.BaseURL, RelayURL: s.RelayURL, SyncEnabled: s.SyncEnabled, LastSync: s.LastSync, DevAccess: s.DevAccess,
	}
	c.mu.Lock()
	st.LinkInFlight = c.linkCancel != nil
	c.mu.Unlock()
	if s.Token == "" || !refresh {
		return st
	}
	var me struct {
		Email     string            `json:"email"`
		PlanSlug  string            `json:"planSlug"`
		PlanName  string            `json:"planName"`
		Limits    models.PlanLimits `json:"limits"`
		DevAccess bool              `json:"devAccess"`
	}
	err := c.request(ctx, http.MethodGet, "/api/device/me", nil, &me, true)
	var ae *apiError
	switch {
	case errors.As(err, &ae) && ae.Status == http.StatusUnauthorized:
		_ = c.cfg.update(func(s *state) { s.Token, s.Email, s.PlanSlug, s.PlanName = "", "", "", "" })
		st.Linked, st.Email, st.PlanSlug, st.PlanName = false, "", "", ""
		st.Error = "This computer was unlinked from your account. Link it again to use remote features."
	case err != nil:
		st.Offline = true
		st.Error = "Cannot reach Volley cloud right now. Showing your last known plan."
	default:
		_ = c.cfg.update(func(s *state) {
			s.Email, s.PlanSlug, s.PlanName, s.Limits, s.DevAccess = me.Email, me.PlanSlug, me.PlanName, me.Limits, me.DevAccess
		})
		st.Email, st.PlanSlug, st.PlanName, st.Limits, st.DevAccess = me.Email, me.PlanSlug, me.PlanName, me.Limits, me.DevAccess
	}
	return st
}

type regionInfo struct {
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Country   string `json:"country"`
	WorkerURL string `json:"workerUrl"`
	IsDev     bool   `json:"isDev"`
	Online    bool   `json:"online"`
	Allowed   bool   `json:"allowed"`
}

// Regions lists the regions the account can see and remembers their worker
// addresses for RemoteRun.
func (c *Client) Regions(ctx context.Context) ([]models.Region, error) {
	if !c.Linked() {
		return nil, errors.New("link your Volley account to use remote regions")
	}
	var infos []regionInfo
	if err := c.request(ctx, http.MethodGet, "/api/regions", nil, &infos, true); err != nil {
		return nil, err
	}
	out := make([]models.Region, 0, len(infos))
	urls := map[string]string{}
	for _, r := range infos {
		urls[r.Slug] = r.WorkerURL
		out = append(out, models.Region{Slug: r.Slug, Name: r.Name, Country: r.Country, Allowed: r.Allowed, IsDev: r.IsDev, Online: r.Online})
	}
	c.mu.Lock()
	c.workerURLs = urls
	c.mu.Unlock()
	return out, nil
}
