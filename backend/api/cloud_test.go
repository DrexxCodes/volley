package api

import (
	"strings"
	"testing"

	"volley/backend/cloud"
	"volley/backend/models"
)

func TestCloudIsIdleUntilLinked(t *testing.T) {
	s, _ := newService(t)
	st := s.CloudStatus(true)
	if st.Linked || st.Offline || st.BaseURL == "" || st.RelayURL == "" {
		t.Fatalf("%+v", st)
	}
	if _, err := s.TunnelStart(models.TunnelConfig{Port: 3000}); err == nil || !strings.Contains(err.Error(), "link your Volley account") {
		t.Fatalf("tunnel without link: %v", err)
	}
	if got := s.TunnelStatus().State; got != "idle" {
		t.Fatalf("state %q", got)
	}
	if _, err := s.CloudRegions(); err == nil {
		t.Fatal("regions without a link should fail")
	}
	res, err := s.SyncNow()
	if err != nil || !res.Disabled {
		t.Fatalf("sync should be disabled: %+v %v", res, err)
	}
	if err := s.TunnelUpdateRules(models.TunnelRules{}); err == nil {
		t.Fatal("updating rules without a tunnel should fail")
	}
}

func TestSyncScrubsCredentials(t *testing.T) {
	r := models.Request{
		Method: "GET", URL: "https://x.test",
		Auth:      models.Auth{Type: "bearer"},
		Headers:   []models.KeyValue{{Key: "Authorization", Value: "Bearer s3cret", Enabled: true}, {Key: "X-Custom", Value: "keep", Enabled: true}, {Key: "X-Mine", Value: "hide", Enabled: true, Secret: true}},
		PreScript: "env.set('t','1')",
	}
	got := scrub(r)
	if got.Auth.Type != "" || got.PreScript != "" {
		t.Fatalf("auth or script kept: %+v", got)
	}
	vals := map[string]string{}
	for _, h := range got.Headers {
		vals[h.Key] = h.Value
	}
	if vals["Authorization"] != "" || vals["X-Mine"] != "" || vals["X-Custom"] != "keep" {
		t.Fatalf("%v", vals)
	}
	if r.Headers[0].Value != "Bearer s3cret" {
		t.Fatal("scrub must not change the original")
	}
}

func TestSyncSourceRoundTrip(t *testing.T) {
	a, _ := newService(t)
	b, _ := newService(t)
	_, _ = a.history.Add(models.HistoryEntry{ID: "h1", Timestamp: 100, Request: models.Request{Method: "GET", URL: "https://a.test", Headers: []models.KeyValue{{Key: "Cookie", Value: "sid=1", Enabled: true}}}, Status: 200})
	_, _ = a.remote.Add(models.RemoteRun{ID: "r1", Method: "GET", URL: "https://a.test", Results: []models.RemoteRegionResult{{Region: "fra", Status: 200}}})

	items, err := syncSource{a}.Export(0)
	if err != nil || len(items) != 2 {
		t.Fatalf("%v %v", items, err)
	}
	kinds := map[string]bool{}
	for _, it := range items {
		kinds[it.Kind] = true
		if it.Kind == kindHistory && strings.Contains(string(it.Payload), "sid=1") {
			t.Fatal("cookie leaked into the payload")
		}
	}
	if !kinds[kindHistory] || !kinds[kindRemoteRun] {
		t.Fatalf("%v", kinds)
	}
	n, err := syncSource{b}.Import(append(items, cloud.Item{Kind: "unknown", ID: "z", Payload: []byte(`{}`)}))
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if len(b.ListHistory()) != 1 || len(b.RemoteRuns()) != 1 {
		t.Fatal("data not imported")
	}
	if n, _ := (syncSource{b}).Import(items); n != 0 {
		t.Fatalf("second import should add nothing, added %d", n)
	}
}
