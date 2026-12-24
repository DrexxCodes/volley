package cloud

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"volley/backend/httpengine"
	"volley/backend/models"
	"volley/cloud/relay/store"
	"volley/cloud/relay/worker"
)

type fakeWeb struct {
	srv       *httptest.Server
	approved  atomic.Bool
	revoked   atomic.Bool
	workerURL string
	pushed    []Item
	pullItems []Item
	planName  atomic.Value
}

func newFakeWeb(t *testing.T) *fakeWeb {
	f := &fakeWeb{}
	f.planName.Store("Pro")
	mux := http.NewServeMux()
	js := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	authed := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") != "Bearer "+store.DevToken || f.revoked.Load() {
			js(w, 401, map[string]string{"error": "unauthorized"})
			return false
		}
		return true
	}
	mux.HandleFunc("/api/device/start", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, map[string]any{"deviceCode": "dc", "userCode": "ABCD-EFGH", "verifyUrl": f.srv.URL + "/link?code=ABCD-EFGH", "interval": 1, "expiresIn": 30})
	})
	mux.HandleFunc("/api/device/poll", func(w http.ResponseWriter, r *http.Request) {
		if !f.approved.Load() {
			js(w, 202, map[string]string{"status": "pending"})
			return
		}
		js(w, 200, map[string]string{"status": "approved", "token": store.DevToken, "email": "dev@volley.local"})
	})
	mux.HandleFunc("/api/device/me", func(w http.ResponseWriter, r *http.Request) {
		if authed(w, r) {
			js(w, 200, map[string]any{"email": "dev@volley.local", "planSlug": "pro", "planName": f.planName.Load(), "limits": map[string]any{"max_tunnels": 3}, "devAccess": true})
		}
	})
	mux.HandleFunc("/api/device/revoke", func(w http.ResponseWriter, r *http.Request) {
		f.revoked.Store(true)
		js(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("/api/regions", func(w http.ResponseWriter, r *http.Request) {
		if authed(w, r) {
			js(w, 200, []map[string]any{
				{"slug": "local", "name": "Local", "country": "NG", "workerUrl": f.workerURL, "isDev": true, "online": true, "allowed": true},
				{"slug": "off", "name": "Off", "country": "XX", "workerUrl": "", "allowed": false},
			})
		}
	})
	mux.HandleFunc("/api/sync/push", func(w http.ResponseWriter, r *http.Request) {
		if !authed(w, r) {
			return
		}
		var in struct{ Items []Item }
		_ = json.NewDecoder(r.Body).Decode(&in)
		f.pushed = append(f.pushed, in.Items...)
		js(w, 200, map[string]any{"accepted": len(in.Items)})
	})
	mux.HandleFunc("/api/sync/pull", func(w http.ResponseWriter, r *http.Request) {
		if authed(w, r) {
			js(w, 200, map[string]any{"items": f.pullItems, "now": 12345})
		}
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func newClient(t *testing.T, f *fakeWeb) *Client {
	c, err := New(t.TempDir(), "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.SaveSettings(models.CloudSettings{BaseURL: f.srv.URL, RelayURL: "ws://localhost:1/_volley/agent", SyncEnabled: true}); err != nil {
		t.Fatal(err)
	}
	return c
}

func link(t *testing.T, c *Client, f *fakeWeb) {
	t.Helper()
	f.approved.Store(true)
	done := make(chan error, 1)
	if _, err := c.StartLink(context.Background(), nil, func(err error) { done <- err }); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(8 * time.Second):
		t.Fatal("link never finished")
	}
}

func TestLinkFlowStoresTokenPrivately(t *testing.T) {
	f := newFakeWeb(t)
	c := newClient(t, f)
	opened := ""
	f.approved.Store(true)
	done := make(chan error, 1)
	sess, err := c.StartLink(context.Background(), func(u string) error { opened = u; return nil }, func(err error) { done <- err })
	if err != nil {
		t.Fatal(err)
	}
	if sess.UserCode != "ABCD-EFGH" || opened != sess.VerifyURL {
		t.Fatalf("%+v opened %q", sess, opened)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !c.Linked() || c.Token() != store.DevToken {
		t.Fatal("token not stored")
	}
	st := c.Status(context.Background(), true)
	if !st.Linked || st.PlanName != "Pro" || st.Limits.MaxTunnels != 3 || !st.DevAccess {
		t.Fatalf("%+v", st)
	}
}

func TestLinkCancel(t *testing.T) {
	f := newFakeWeb(t)
	c := newClient(t, f)
	done := make(chan error, 1)
	if _, err := c.StartLink(context.Background(), nil, func(err error) { done <- err }); err != nil {
		t.Fatal(err)
	}
	c.CancelLink()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "cancelled") {
			t.Fatalf("got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel did not stop the link")
	}
	if c.Linked() {
		t.Fatal("must not be linked")
	}
}

func TestOfflineFallbackAndRevokedToken(t *testing.T) {
	f := newFakeWeb(t)
	c := newClient(t, f)
	link(t, c, f)
	c.Status(context.Background(), true)

	f.srv.Close()
	st := c.Status(context.Background(), true)
	if !st.Linked || !st.Offline || st.PlanName != "Pro" {
		t.Fatalf("offline fallback: %+v", st)
	}

	f2 := newFakeWeb(t)
	if _, err := c.SaveSettings(models.CloudSettings{BaseURL: f2.srv.URL, RelayURL: "ws://localhost:1/x", SyncEnabled: true}); err != nil {
		t.Fatal(err)
	}
	f2.revoked.Store(true)
	st = c.Status(context.Background(), true)
	if st.Linked || c.Linked() || st.Error == "" {
		t.Fatalf("revoked token should unlink: %+v", st)
	}
}

func TestUnlinkRevokes(t *testing.T) {
	f := newFakeWeb(t)
	c := newClient(t, f)
	link(t, c, f)
	if err := c.Unlink(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.Linked() || !f.revoked.Load() {
		t.Fatal("not unlinked or not revoked")
	}
}

func TestSettingsValidation(t *testing.T) {
	c, _ := New(t.TempDir(), "t")
	if _, err := c.SaveSettings(models.CloudSettings{BaseURL: "ftp://x", RelayURL: ""}); err == nil {
		t.Fatal("bad base url accepted")
	}
	if _, err := c.SaveSettings(models.CloudSettings{BaseURL: "https://x.test", RelayURL: "https://x.test"}); err == nil {
		t.Fatal("bad relay url accepted")
	}
	got, err := c.SaveSettings(models.CloudSettings{})
	if err != nil || got.BaseURL != DefaultBaseURL || got.RelayURL != DefaultRelayURL {
		t.Fatalf("%+v %v", got, err)
	}
}

type memSource struct {
	out []Item
	in  []Item
}

func (m *memSource) Export(since int64) ([]Item, error) { return m.out, nil }
func (m *memSource) Import(items []Item) (int, error) {
	m.in = append(m.in, items...)
	return len(items), nil
}

func TestSyncPushesAndPulls(t *testing.T) {
	f := newFakeWeb(t)
	c := newClient(t, f)
	link(t, c, f)
	f.pullItems = []Item{{Kind: "history", ID: "remote-1", UpdatedAt: 5, Payload: json.RawMessage(`{"a":1}`)}}
	big := json.RawMessage(`"` + strings.Repeat("x", maxItemSize+10) + `"`)
	src := &memSource{out: []Item{
		{Kind: "history", ID: "a", UpdatedAt: 1, Payload: json.RawMessage(`{}`)},
		{Kind: "remote_run", ID: "too-big", UpdatedAt: 2, Payload: big},
	}}
	res, err := c.Sync(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	if res.Pushed != 1 || res.Pulled != 1 || len(f.pushed) != 1 || f.pushed[0].ID != "a" || len(src.in) != 1 {
		t.Fatalf("%+v pushed=%v in=%v", res, f.pushed, src.in)
	}
	if c.Status(context.Background(), false).LastSync != 12345 {
		t.Fatal("last sync not stored")
	}
}

func TestSyncDisabledWhenOffOrUnlinked(t *testing.T) {
	f := newFakeWeb(t)
	c := newClient(t, f)
	if res, _ := c.Sync(context.Background(), &memSource{}); !res.Disabled {
		t.Fatal("unlinked sync should be disabled")
	}
	link(t, c, f)
	_ = c.SetSyncEnabled(false)
	if res, _ := c.Sync(context.Background(), &memSource{}); !res.Disabled {
		t.Fatal("sync switched off should be disabled")
	}
}

func TestRemoteRunThroughRealWorker(t *testing.T) {
	st, _ := store.OpenFile("")
	w := worker.New(worker.Config{Region: "local", Dev: true, AllowPrivate: true, Version: "t"}, st)
	mux := http.NewServeMux()
	w.Routes(mux)
	ws := httptest.NewServer(mux)
	defer ws.Close()
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Seen", r.Header.Get("X-Test"))
		_, _ = w.Write([]byte("pong"))
	}))
	defer target.Close()

	f := newFakeWeb(t)
	f.workerURL = ws.URL
	c := newClient(t, f)
	link(t, c, f)

	regions, err := c.Regions(context.Background())
	if err != nil || len(regions) != 2 || regions[0].Slug != "local" || !regions[0].IsDev {
		t.Fatalf("%v %v", regions, err)
	}
	spec := httpengine.Spec{Method: "GET", URL: target.URL, Headers: []models.KeyValue{{Key: "X-Test", Value: "1", Enabled: true}}}
	res, err := c.RemoteRun(context.Background(), spec, RemoteOptions{TimeoutMs: 5000, VerifyTLS: true}, models.RemoteRunConfig{Regions: []string{"local", "off"}, Repeat: 3, Concurrency: 2})
	if err != nil {
		t.Fatal(err)
	}
	if res[0].Status != 200 || res[0].Body != "pong" || len(res[0].Samples) != 3 || res[0].Region != "local" {
		t.Fatalf("%+v", res[0])
	}
	if res[1].Error == "" {
		t.Fatalf("unavailable region should report an error: %+v", res[1])
	}
}

func TestRemoteRunNeedsLink(t *testing.T) {
	c, _ := New(t.TempDir(), "t")
	if _, err := c.RemoteRun(context.Background(), httpengine.Spec{}, RemoteOptions{}, models.RemoteRunConfig{Regions: []string{"x"}}); err == nil {
		t.Fatal("expected an error")
	}
}
