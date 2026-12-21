// Package mock is a small local HTTP mock server. Routes are matched by method
// and path (with :param segments and a trailing * wildcard) and answer with a
// configured status, headers, body and optional delay.
package mock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"volley/backend/fsutil"
	"volley/backend/internal/ids"
	"volley/backend/models"
)

const maxLogs = 500

// Server owns the mock configuration and the running listener.
type Server struct {
	mu     sync.Mutex
	path   string
	cfg    models.MockConfig
	srv    *http.Server
	status models.MockStatus
	logs   []models.MockLog
	onLog  func(models.MockLog)
}

// New loads (or creates) the mock configuration at <workspace>/mock.json.
// onLog is called for every received request and may be nil.
func New(workspace string, onLog func(models.MockLog)) *Server {
	s := &Server{path: filepath.Join(workspace, "mock.json"), onLog: onLog}
	s.cfg = models.MockConfig{Port: 4010, CORS: true, Routes: []models.MockRoute{}}
	if fsutil.Exists(s.path) {
		var c models.MockConfig
		if fsutil.ReadJSON(s.path, &c) == nil {
			s.cfg = c
		}
	} else {
		s.cfg.Routes = []models.MockRoute{{
			ID: ids.New(), Enabled: true, Method: "GET", Path: "/hello/:name", Status: 200,
			Headers: []models.KeyValue{{Key: "Content-Type", Value: "application/json", Enabled: true}},
			Body:    `{"message": "Hello {{params.name}}", "id": "{{$guid}}"}`,
		}}
	}
	s.normalize()
	return s
}

func (s *Server) normalize() {
	if s.cfg.Port <= 0 || s.cfg.Port > 65535 {
		s.cfg.Port = 4010
	}
	if s.cfg.Routes == nil {
		s.cfg.Routes = []models.MockRoute{}
	}
	for i := range s.cfg.Routes {
		r := &s.cfg.Routes[i]
		if r.ID == "" {
			r.ID = ids.New()
		}
		if r.Status == 0 {
			r.Status = 200
		}
		if r.Method == "" {
			r.Method = "*"
		}
		if r.Headers == nil {
			r.Headers = []models.KeyValue{}
		}
		if !strings.HasPrefix(r.Path, "/") {
			r.Path = "/" + r.Path
		}
	}
}

// Config returns a copy of the configuration.
func (s *Server) Config() models.MockConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.cfg
	c.Routes = append([]models.MockRoute{}, s.cfg.Routes...)
	return c
}

// SaveConfig stores and persists a new configuration. Routes take effect
// immediately, a changed port needs a restart.
func (s *Server) SaveConfig(c models.MockConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cfg = c
	s.normalize()
	return fsutil.WriteJSON(s.path, s.cfg)
}

// Status reports whether the server is running.
func (s *Server) Status() models.MockStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Start begins listening on 127.0.0.1:<port>.
func (s *Server) Start() models.MockStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		return s.status
	}
	addr := fmt.Sprintf("127.0.0.1:%d", s.cfg.Port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		s.status = models.MockStatus{Port: s.cfg.Port, Error: err.Error()}
		return s.status
	}
	srv := &http.Server{Handler: http.HandlerFunc(s.handle), ReadHeaderTimeout: 10 * time.Second}
	s.srv = srv
	s.status = models.MockStatus{Running: true, Port: s.cfg.Port, URL: "http://" + addr}
	go func() { _ = srv.Serve(ln) }()
	return s.status
}

// Stop shuts the listener down.
func (s *Server) Stop() models.MockStatus {
	s.mu.Lock()
	srv := s.srv
	s.srv = nil
	s.status = models.MockStatus{Port: s.cfg.Port}
	st := s.status
	s.mu.Unlock()
	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
	return st
}

// Logs returns the recent request log, oldest first.
func (s *Server) Logs() []models.MockLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.MockLog{}, s.logs...)
}

// ClearLogs empties the request log.
func (s *Server) ClearLogs() {
	s.mu.Lock()
	s.logs = nil
	s.mu.Unlock()
}

func (s *Server) record(l models.MockLog) {
	s.mu.Lock()
	s.logs = append(s.logs, l)
	if len(s.logs) > maxLogs {
		s.logs = s.logs[len(s.logs)-maxLogs:]
	}
	cb := s.onLog
	s.mu.Unlock()
	if cb != nil {
		cb(l)
	}
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	cors := s.cfg.CORS
	routes := append([]models.MockRoute{}, s.cfg.Routes...)
	s.mu.Unlock()

	bodyBytes, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	logEntry := models.MockLog{
		Time: time.Now().UnixMilli(), Method: r.Method, Path: r.URL.Path,
		Query: r.URL.RawQuery, Body: string(bodyBytes),
	}

	if cors {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS")
		reqHeaders := r.Header.Get("Access-Control-Request-Headers")
		if reqHeaders == "" {
			reqHeaders = "*"
		}
		h.Set("Access-Control-Allow-Headers", reqHeaders)
		h.Set("Access-Control-Max-Age", "600")
	}

	route, params := match(routes, r.Method, r.URL.Path)
	if route == nil {
		if cors && r.Method == http.MethodOptions {
			logEntry.Status = http.StatusNoContent
			s.record(logEntry)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		logEntry.Status = http.StatusNotFound
		s.record(logEntry)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"no mock route matches ` + r.Method + ` ` + jsonEscape(r.URL.Path) + `"}`))
		return
	}
	logEntry.RouteID = route.ID
	logEntry.Status = route.Status

	if route.DelayMs > 0 {
		select {
		case <-time.After(time.Duration(route.DelayMs) * time.Millisecond):
		case <-r.Context().Done():
			return
		}
	}
	ctx := templateCtx{params: params, query: r.URL.Query(), header: r.Header, body: string(bodyBytes)}
	for _, h := range route.Headers {
		if h.Enabled && h.Key != "" {
			w.Header().Add(h.Key, render(h.Value, ctx))
		}
	}
	s.record(logEntry)
	w.WriteHeader(route.Status)
	if r.Method != http.MethodHead {
		_, _ = io.WriteString(w, render(route.Body, ctx))
	}
}

func jsonEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s)
}

// match returns the first enabled route that fits. Exact (non wildcard)
// routes win over wildcard ones.
func match(routes []models.MockRoute, method, path string) (*models.MockRoute, map[string]string) {
	var wild *models.MockRoute
	var wildParams map[string]string
	for i := range routes {
		r := &routes[i]
		if !r.Enabled {
			continue
		}
		if r.Method != "*" && !strings.EqualFold(r.Method, method) {
			continue
		}
		params, ok := matchPath(r.Path, path)
		if !ok {
			continue
		}
		if strings.HasSuffix(r.Path, "*") {
			if wild == nil {
				wild, wildParams = r, params
			}
			continue
		}
		return r, params
	}
	return wild, wildParams
}

func matchPath(pattern, path string) (map[string]string, bool) {
	pp := splitPath(pattern)
	ap := splitPath(path)
	params := map[string]string{}
	for i, seg := range pp {
		if seg == "*" && i == len(pp)-1 {
			params["wildcard"] = strings.Join(ap[min(i, len(ap)):], "/")
			return params, true
		}
		if i >= len(ap) {
			return nil, false
		}
		if strings.HasPrefix(seg, ":") {
			params[seg[1:]] = ap[i]
			continue
		}
		if seg != ap[i] {
			return nil, false
		}
	}
	return params, len(pp) == len(ap)
}

func splitPath(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

type templateCtx struct {
	params map[string]string
	query  map[string][]string
	header http.Header
	body   string
}

// render expands {{params.x}}, {{query.x}}, {{header.x}}, {{body}},
// {{$guid}}, {{$timestamp}} and {{$randomInt}}.
func render(tpl string, c templateCtx) string {
	if !strings.Contains(tpl, "{{") {
		return tpl
	}
	var b strings.Builder
	for {
		i := strings.Index(tpl, "{{")
		if i < 0 {
			b.WriteString(tpl)
			break
		}
		j := strings.Index(tpl[i:], "}}")
		if j < 0 {
			b.WriteString(tpl)
			break
		}
		b.WriteString(tpl[:i])
		key := strings.TrimSpace(tpl[i+2 : i+j])
		if v, ok := lookup(key, c); ok {
			b.WriteString(v)
		} else {
			b.WriteString(tpl[i : i+j+2])
		}
		tpl = tpl[i+j+2:]
	}
	return b.String()
}

func lookup(key string, c templateCtx) (string, bool) {
	switch {
	case key == "$guid" || key == "$uuid":
		return ids.UUID(), true
	case key == "$timestamp":
		return strconv.FormatInt(time.Now().Unix(), 10), true
	case key == "$randomInt":
		return strconv.Itoa(ids.Intn(1000)), true
	case key == "body":
		return c.body, true
	case strings.HasPrefix(key, "params."):
		v, ok := c.params[key[7:]]
		return v, ok
	case strings.HasPrefix(key, "query."):
		if vs := c.query[key[6:]]; len(vs) > 0 {
			return vs[0], true
		}
		return "", true
	case strings.HasPrefix(key, "header."):
		return c.header.Get(key[7:]), true
	}
	return "", false
}

// ErrNotRunning is returned by helpers that need a running server.
var ErrNotRunning = errors.New("mock server is not running")
