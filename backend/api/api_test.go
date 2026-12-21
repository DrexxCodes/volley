package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"volley/backend/models"
)

type events struct {
	mu sync.Mutex
	m  map[string]int
}

func (e *events) emit(name string, _ any) {
	e.mu.Lock()
	e.m[name]++
	e.mu.Unlock()
}

func newService(t *testing.T) (*Service, *events) {
	t.Helper()
	dir := t.TempDir()
	ev := &events{m: map[string]int{}}
	s, err := New(Options{
		Version: "test", ConfigDir: filepath.Join(dir, "config"), DefaultWorkspace: filepath.Join(dir, "ws"),
		Emit: ev.emit,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Shutdown)
	return s, ev
}

func TestSendSaveCaptureAndHistory(t *testing.T) {
	var gotAuth, gotTeam string
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotTeam = r.Header.Get("Authorization"), r.Header.Get("X-Team")
		if r.URL.Path == "/login" {
			_, _ = w.Write([]byte(`{"token":"tok-9"}`))
			return
		}
		_, _ = w.Write([]byte(`ok`))
	}))
	defer api.Close()

	s, _ := newService(t)
	col, err := s.CreateCollection("Shop")
	if err != nil {
		t.Fatal(err)
	}
	// Collection level headers, auth and variables are inherited.
	meta, _ := s.GetFolderMeta(col.Path)
	meta.Headers = []models.KeyValue{{Key: "X-Team", Value: "drexx", Enabled: true}}
	meta.Auth = models.Auth{Type: models.AuthBearer, Token: "{{token}}"}
	meta.Variables = []models.KeyValue{{Key: "base", Value: api.URL, Enabled: true}}
	if err := s.SaveFolderMeta(col.Path, meta); err != nil {
		t.Fatal(err)
	}
	env, err := s.SaveEnvironment(models.Environment{Name: "Dev", Variables: []models.KeyValue{{Key: "token", Value: "initial", Enabled: true}}})
	if err != nil || env.ID != "dev" {
		t.Fatalf("env: %+v %v", env, err)
	}
	if err := s.SetActiveEnvironment(env.ID); err != nil {
		t.Fatal(err)
	}

	login, err := s.CreateRequest(col.Path, models.Request{
		Name: "Login", Method: "POST", URL: "{{base}}/login",
		Captures: []models.Capture{{ID: "c", Enabled: true, Variable: "token", Source: "json", Path: "token"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	profile, _ := s.CreateRequest(col.Path, models.Request{Name: "Profile", Method: "GET", URL: "{{base}}/me"})

	saved, _ := s.GetRequest(login.Path)
	resp := s.SendRequest(saved, login.Path, "run-1")
	if resp.Error != "" || resp.Status != 200 || gotAuth != "Bearer initial" || gotTeam != "drexx" {
		t.Fatalf("login: err=%q status=%d auth=%q team=%q", resp.Error, resp.Status, gotAuth, gotTeam)
	}
	// The captured token was written into the active environment.
	envs, _ := s.ListEnvironments()
	if len(envs) != 1 || envs[0].Variables[0].Value != "tok-9" {
		t.Fatalf("env after capture: %+v", envs)
	}
	p, _ := s.GetRequest(profile.Path)
	resp = s.SendRequest(p, profile.Path, "run-2")
	if resp.Status != 200 || gotAuth != "Bearer tok-9" {
		t.Fatalf("profile used stale token: status=%d auth=%q", resp.Status, gotAuth)
	}
	if h := s.ListHistory(); len(h) != 2 || h[0].Request.Name != "Profile" || h[0].Path != profile.Path {
		t.Fatalf("history: %+v", h)
	}

	vars, _ := s.ListVariables(profile.Path)
	got := map[string]string{}
	for _, v := range vars {
		got[v.Key] = v.Source
	}
	if got["base"] != "collection" || got["token"] != "environment" {
		t.Fatalf("variables: %v", got)
	}

}

func TestRunnerSnippetsImportExportMock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fail" {
			w.WriteHeader(500)
		}
		_, _ = w.Write([]byte(`{"n":1}`))
	}))
	defer srv.Close()

	s, ev := newService(t)
	col, _ := s.CreateCollection("Suite")
	good, _ := s.CreateRequest(col.Path, models.Request{Name: "Good", Method: "GET", URL: srv.URL + "/ok",
		Assertions: []models.Assertion{{ID: "1", Enabled: true, Target: "status", Operator: "equals", Expected: "200"}}})
	_, _ = s.CreateRequest(col.Path, models.Request{Name: "Bad", Method: "GET", URL: srv.URL + "/fail",
		Assertions: []models.Assertion{{ID: "1", Enabled: true, Target: "status", Operator: "equals", Expected: "200"}}})

	sum, err := s.RunCollection(models.RunConfig{Path: col.Path, Iterations: 2}, "r1")
	if err != nil || sum.Total != 4 || sum.Passed != 2 || sum.Failed != 2 {
		t.Fatalf("run: %+v %v", sum, err)
	}
	ev.mu.Lock()
	n := ev.m["runner:progress"]
	ev.mu.Unlock()
	if n != 4 {
		t.Fatalf("progress events: %d", n)
	}
	if len(s.ListHistory()) != 0 {
		t.Fatal("runner requests must not flood the history")
	}
	if _, err := s.RunCollection(models.RunConfig{Path: "nope"}, ""); err == nil {
		t.Fatal("missing path must fail")
	}

	// Load test through the service.
	lr, err := s.RunLoadTest(models.LoadConfig{Path: good.Path, Concurrency: 3, TotalRequests: 30}, "l1")
	if err != nil || lr.Total != 30 || lr.Success != 30 {
		t.Fatalf("load: %+v %v", lr, err)
	}

	// Snippets resolve variables.
	snip, err := s.GenerateSnippet("curl", models.Request{Method: "POST", URL: srv.URL + "/x",
		Body: models.Body{Mode: models.BodyJSON, Raw: `{"a":1}`}}, "")
	if err != nil || !strings.Contains(snip, "--data-raw '{\"a\":1}'") || !strings.Contains(snip, "Content-Type: application/json") {
		t.Fatalf("snippet: %q %v", snip, err)
	}

	// Export then import round trip, both formats.
	for _, format := range []string{"volley", "postman"} {
		file, err := s.ExportCollection(col.Path, format)
		if err != nil || file.Content == "" || !strings.HasSuffix(file.FileName, ".json") {
			t.Fatalf("export %s: %+v %v", format, file, err)
		}
		res, err := s.ImportData("auto", file.Content)
		if err != nil || res.Requests != 2 || len(res.Collections) != 1 {
			t.Fatalf("import %s: %+v %v", format, res, err)
		}
	}
	tree, _ := s.ListCollections()
	if len(tree) != 3 {
		t.Fatalf("collections after imports: %d", len(tree))
	}

	// Import cURL.
	res, err := s.ImportData("auto", `curl -X POST https://api.test/v1/x -H 'Content-Type: application/json' -d '{"a":1}'`)
	if err != nil || res.Format != "curl" || res.Requests != 1 {
		t.Fatalf("curl import: %+v %v", res, err)
	}

	// Mock server end to end: save, start, call, stop.
	cfg := s.GetMockConfig()
	cfg.Port = 45873
	if err := s.SaveMockConfig(cfg); err != nil {
		t.Fatal(err)
	}
	st := s.StartMock()
	if !st.Running {
		t.Fatalf("mock: %+v", st)
	}
	r := s.SendRequest(models.Request{Method: "GET", URL: st.URL + "/hello/Ada"}, "", "")
	if r.Status != 200 || !strings.Contains(r.Body, "Hello Ada") {
		t.Fatalf("mock response: %d %s %s", r.Status, r.Body, r.Error)
	}
	if len(s.GetMockLogs()) != 1 {
		t.Fatal("mock log missing")
	}
	if s.StopMock().Running {
		t.Fatal("mock still running")
	}
}

func TestSettingsWorkspaceSwitchAndCancel(t *testing.T) {
	s, _ := newService(t)
	_, _ = s.CreateCollection("One")
	cur := s.GetSettings()
	cur.Theme = "light"
	cur.WorkspaceDir = filepath.Join(t.TempDir(), "other")
	saved, err := s.SaveSettings(cur)
	if err != nil || saved.Theme != "light" {
		t.Fatalf("save: %+v %v", saved, err)
	}
	tree, _ := s.ListCollections()
	if len(tree) != 0 || s.AppInfo().WorkspaceDir != cur.WorkspaceDir {
		t.Fatalf("workspace not switched: %d %s", len(tree), s.AppInfo().WorkspaceDir)
	}

	// Cancel aborts an in-flight request.
	block := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()
	defer close(block)
	done := make(chan *models.Response, 1)
	go func() { done <- s.SendRequest(models.Request{Method: "GET", URL: slow.URL}, "", "slow") }()
	for i := 0; i < 200; i++ {
		s.runMu.Lock()
		_, ok := s.runs["slow"]
		s.runMu.Unlock()
		if ok {
			break
		}
		<-timeTick()
	}
	s.Cancel("slow")
	resp := <-done
	if !resp.Cancelled {
		t.Fatalf("expected cancelled response: %+v", resp)
	}
	if len(s.ListHistory()) != 0 {
		t.Fatal("cancelled requests must not be recorded")
	}
}

func timeTick() <-chan time.Time { return time.After(5 * time.Millisecond) }
