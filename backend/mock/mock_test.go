package mock

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"volley/backend/models"
)

func get(t *testing.T, method, url string) (int, string, http.Header) {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader("payload"))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b), res.Header
}

func TestServerRoutes(t *testing.T) {
	var logged int
	s := New(t.TempDir(), func(models.MockLog) { logged++ })
	if err := s.SaveConfig(models.MockConfig{Port: 0, CORS: true, Routes: []models.MockRoute{
		{Enabled: true, Method: "GET", Path: "/users/:id", Status: 200,
			Headers: []models.KeyValue{{Key: "X-Id", Value: "{{params.id}}", Enabled: true}},
			Body:    `{"id":"{{params.id}}","q":"{{query.q}}","ua":"{{header.X-Test}}"}`},
		{Enabled: true, Method: "*", Path: "/files/*", Status: 202, Body: "wild {{params.wildcard}}"},
		{Enabled: true, Method: "GET", Path: "/files/special", Status: 200, Body: "exact"},
		{Enabled: false, Method: "GET", Path: "/off", Status: 200},
		{Enabled: true, Method: "POST", Path: "/echo", Status: 201, Body: "{{body}}"},
	}}); err != nil {
		t.Fatal(err)
	}
	// Pick a free port.
	cfg := s.Config()
	cfg.Port = 45871
	_ = s.SaveConfig(cfg)
	st := s.Start()
	if !st.Running {
		t.Fatalf("start failed: %+v", st)
	}
	defer s.Stop()

	code, body, hdr := get(t, "GET", st.URL+"/users/42?q=hi")
	if code != 200 || hdr.Get("X-Id") != "42" || !strings.Contains(body, `"id":"42"`) || !strings.Contains(body, `"q":"hi"`) {
		t.Fatalf("users: %d %s %v", code, body, hdr)
	}
	if hdr.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("cors header missing")
	}
	if code, body, _ := get(t, "GET", st.URL+"/files/special"); code != 200 || body != "exact" {
		t.Fatalf("exact should beat wildcard: %d %s", code, body)
	}
	if code, body, _ := get(t, "PUT", st.URL+"/files/a/b"); code != 202 || body != "wild a/b" {
		t.Fatalf("wildcard: %d %s", code, body)
	}
	if code, body, _ := get(t, "POST", st.URL+"/echo"); code != 201 || body != "payload" {
		t.Fatalf("echo: %d %s", code, body)
	}
	if code, _, _ := get(t, "GET", st.URL+"/off"); code != 404 {
		t.Fatalf("disabled route: %d", code)
	}
	if code, _, _ := get(t, "OPTIONS", st.URL+"/anything"); code != 204 {
		t.Fatalf("cors preflight: %d", code)
	}
	if len(s.Logs()) != 6 || logged != 6 {
		t.Fatalf("logs=%d callbacks=%d", len(s.Logs()), logged)
	}
	if st2 := s.Stop(); st2.Running {
		t.Fatal("still running")
	}
	if s.Status().Running {
		t.Fatal("status still running")
	}
}

func TestMatchPath(t *testing.T) {
	cases := []struct {
		pattern, path string
		ok            bool
	}{
		{"/a/:b", "/a/1", true},
		{"/a/:b", "/a/1/2", false},
		{"/a/:b", "/a", false},
		{"/a/*", "/a/x/y", true},
		{"/a/*", "/a", true},
		{"/", "/", true},
	}
	for _, c := range cases {
		if _, ok := matchPath(c.pattern, c.path); ok != c.ok {
			t.Errorf("%s vs %s: got %v", c.pattern, c.path, ok)
		}
	}
}

func TestPortInUse(t *testing.T) {
	a := New(t.TempDir(), nil)
	cfg := a.Config()
	cfg.Port = 45872
	_ = a.SaveConfig(cfg)
	if !a.Start().Running {
		t.Fatal("first start")
	}
	defer a.Stop()
	b := New(t.TempDir(), nil)
	_ = b.SaveConfig(cfg)
	if st := b.Start(); st.Running || st.Error == "" {
		t.Fatalf("expected port in use error: %+v", st)
	}
}
