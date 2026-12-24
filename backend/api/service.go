// Package api is the single object bound to the Wails frontend. Every
// exported method of Service becomes a function the React UI can call as
// window.go.api.Service.<Method>. The methods are thin: they combine the
// stores and engines from the other backend packages.
package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"runtime"
	"sync"

	"volley/backend/cloud"
	"volley/backend/collections"
	"volley/backend/environments"
	"volley/backend/executor"
	"volley/backend/history"
	"volley/backend/mirror"
	"volley/backend/mock"
	"volley/backend/models"
	"volley/backend/protocols"
	"volley/backend/remoteruns"
	"volley/backend/settings"
	"volley/backend/tunnel"
)

// Options configures a Service.
type Options struct {
	Version          string
	Changelog        string // CHANGELOG.md, bundled for the What's new window
	Quit             func() // closes the app so an update can install
	ConfigDir        string // settings.json and history.json live here
	DefaultWorkspace string // used until the user picks another folder
	Scripter         executor.Scripter
	// Emit publishes an event to the UI. It may be called from any goroutine.
	Emit func(name string, data any)
	// OpenURL opens a URL in the system browser (OAuth2 authorization).
	OpenURL func(url string) error
}

type workspaceStores struct {
	dir  string
	cols *collections.Store
	envs *environments.Store
	mock *mock.Server
}

// Service implements the backend API of the UI.
type Service struct {
	opts     Options
	settings *settings.Store
	history  *history.Store
	hub      *protocols.Hub
	mirror   *mirror.Mirror

	mu sync.RWMutex
	ws *workspaceStores

	jarMu sync.Mutex
	jar   *cookiejar.Jar

	envMu sync.Mutex

	runMu sync.Mutex
	runs  map[string]context.CancelFunc

	// Optional cloud features. All of them stay idle until an account is linked.
	cloud    *cloud.Client
	remote   *remoteruns.Store
	tunMu    sync.Mutex
	tun      *tunnel.Client
	tunLogs  []models.TunnelLog
	stopSync chan struct{}
}

// New opens the settings, history and the configured workspace.
func New(o Options) (*Service, error) {
	if o.ConfigDir == "" || o.DefaultWorkspace == "" {
		return nil, errors.New("config and workspace directories are required")
	}
	st, err := settings.Open(o.ConfigDir, o.DefaultWorkspace)
	if err != nil {
		return nil, err
	}
	cur := st.Get()
	hist, err := history.Open(o.ConfigDir, cur.HistoryLimit)
	if err != nil {
		return nil, err
	}
	cl, err := cloud.New(o.ConfigDir, o.Version)
	if err != nil {
		return nil, err
	}
	rr, err := remoteruns.Open(o.ConfigDir)
	if err != nil {
		return nil, err
	}
	jar, _ := cookiejar.New(nil)
	s := &Service{
		opts: o, settings: st, history: hist, jar: jar, runs: map[string]context.CancelFunc{},
		cloud: cl, remote: rr, stopSync: make(chan struct{}),
	}
	s.hub = protocols.NewHub(func(e models.StreamEvent) { s.emit("stream:event", e) })
	s.mirror = mirror.New(func(e mirror.Entry) { s.emit("mirror:entry", e) })
	if err := s.openWorkspace(cur.WorkspaceDir); err != nil {
		// Fall back to the default workspace so the app still starts.
		if err2 := s.openWorkspace(o.DefaultWorkspace); err2 != nil {
			return nil, err
		}
	}
	go s.syncLoop()
	return s, nil
}

func (s *Service) emit(name string, data any) {
	if s.opts.Emit != nil {
		s.opts.Emit(name, data)
	}
}

func (s *Service) openWorkspace(dir string) error {
	cols, err := collections.Open(dir)
	if err != nil {
		return err
	}
	envs, err := environments.Open(dir)
	if err != nil {
		return err
	}
	_ = collections.EnsureWorkspaceFiles(dir)
	srv := mock.New(dir, func(l models.MockLog) { s.emit("mock:log", l) })
	s.mu.Lock()
	old := s.ws
	s.ws = &workspaceStores{dir: dir, cols: cols, envs: envs, mock: srv}
	s.mu.Unlock()
	if old != nil {
		old.mock.Stop()
	}
	return nil
}

func (s *Service) stores() *workspaceStores {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.ws
}

func (s *Service) cookieJar() http.CookieJar {
	s.jarMu.Lock()
	defer s.jarMu.Unlock()
	return s.jar
}

// register creates a cancellable context for a run id.
func (s *Service) register(id string) (context.Context, func()) {
	ctx, cancel := context.WithCancel(context.Background())
	if id == "" {
		return ctx, cancel
	}
	s.runMu.Lock()
	if old, ok := s.runs[id]; ok {
		old()
	}
	s.runs[id] = cancel
	s.runMu.Unlock()
	return ctx, func() {
		cancel()
		s.runMu.Lock()
		delete(s.runs, id)
		s.runMu.Unlock()
	}
}

// Cancel aborts a running request, collection run or load test.
func (s *Service) Cancel(runID string) {
	s.runMu.Lock()
	cancel := s.runs[runID]
	s.runMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// AppInfo describes the running application.
func (s *Service) AppInfo() models.AppInfo {
	return models.AppInfo{
		Name: "Volley", Version: s.opts.Version, Platform: runtime.GOOS,
		ConfigDir: s.opts.ConfigDir, WorkspaceDir: s.stores().dir,
	}
}

// Shutdown stops background work. The app calls it when the window closes.
func (s *Service) Shutdown() {
	close(s.stopSync)
	s.tunMu.Lock()
	if s.tun != nil {
		s.tun.Stop()
	}
	s.tunMu.Unlock()
	s.hub.CloseAll()
	s.mirror.Stop()
	s.runMu.Lock()
	for _, c := range s.runs {
		c()
	}
	s.runMu.Unlock()
	if st := s.stores(); st != nil {
		st.mock.Stop()
	}
}
