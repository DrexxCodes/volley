// Package tunnel is the desktop side of a Volley remote tunnel. It dials the
// relay, receives forwarded requests and sends them to a port on this machine.
// Only the configured local port is ever reachable through it.
package tunnel

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"volley/backend/models"
	"volley/backend/tunnel/wire"
)

// States of the client.
const (
	StateIdle         = "idle"
	StateConnecting   = "connecting"
	StateOnline       = "online"
	StateReconnecting = "reconnecting"
	StateError        = "error"
)

// Config is everything a client needs.
type Config struct {
	RelayURL  string // ws:// or wss:// address of the relay agent endpoint
	Token     string // device token of the linked account
	Name      string // wanted name, empty for a generated one
	Port      int
	LocalHost string // defaults to 127.0.0.1
	Rules     models.TunnelRules
	Version   string
}

// Callbacks receive what happens. All are optional and may run on any goroutine.
type Callbacks struct {
	OnStatus func(models.TunnelStatus)
	OnLog    func(models.TunnelLog)
	// OnReady runs after each successful handshake with the account details.
	OnReady func(*wire.Msg)
}

// Client keeps one tunnel alive.
type Client struct {
	cfg Config
	cb  Callbacks

	mu       sync.Mutex
	status   models.TunnelStatus
	conn     *wire.Conn
	rules    models.TunnelRules
	maxBody  int64
	maxSec   int
	cancel   context.CancelFunc
	done     chan struct{}
	requests atomic.Int64
	bytesIn  atomic.Int64
	bytesOut atomic.Int64

	http *http.Client
	sem  chan struct{}
}

// New creates a client. Call Start to connect.
func New(cfg Config, cb Callbacks) *Client {
	if cfg.LocalHost == "" {
		cfg.LocalHost = "127.0.0.1"
	}
	c := &Client{cfg: cfg, cb: cb, rules: cfg.Rules, sem: make(chan struct{}, 64)}
	c.http = &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport: &http.Transport{
			Proxy:               nil, // the target is on this machine
			MaxIdleConnsPerHost: 8,
			IdleConnTimeout:     60 * time.Second,
		},
	}
	c.status = models.TunnelStatus{State: StateIdle, Port: cfg.Port}
	return c
}

// Status returns a snapshot.
func (c *Client) Status() models.TunnelStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := c.status
	s.Requests = c.requests.Load()
	s.BytesIn = c.bytesIn.Load()
	s.BytesOut = c.bytesOut.Load()
	return s
}

func (c *Client) setStatus(f func(*models.TunnelStatus)) {
	c.mu.Lock()
	f(&c.status)
	c.mu.Unlock()
	if c.cb.OnStatus != nil {
		c.cb.OnStatus(c.Status())
	}
}

// Start connects and waits for the relay to accept the tunnel. When it
// returns nil the tunnel is online and a background loop keeps it alive.
func (c *Client) Start(ctx context.Context) error {
	if c.cfg.Port < 1 || c.cfg.Port > 65535 {
		return errors.New("choose a port between 1 and 65535")
	}
	if c.cfg.Token == "" {
		return errors.New("link your Volley account first")
	}
	runCtx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.done = make(chan struct{})

	c.setStatus(func(s *models.TunnelStatus) { *s = models.TunnelStatus{State: StateConnecting, Port: c.cfg.Port} })
	conn, ready, err := c.connect(ctx)
	if err != nil {
		cancel()
		close(c.done)
		c.setStatus(func(s *models.TunnelStatus) { s.State = StateError; s.Error = err.Error() })
		return err
	}
	c.applyReady(conn, ready)
	go c.run(runCtx, conn)
	return nil
}

// Stop closes the tunnel.
func (c *Client) Stop() {
	if c.cancel != nil {
		c.cancel()
		<-c.done
	}
	c.setStatus(func(s *models.TunnelStatus) {
		*s = models.TunnelStatus{State: StateIdle, Port: c.cfg.Port}
	})
}

// UpdateRules replaces the rules of a live tunnel without reconnecting.
func (c *Client) UpdateRules(r models.TunnelRules) error {
	c.mu.Lock()
	conn := c.conn
	c.rules = r
	c.mu.Unlock()
	if conn == nil {
		return nil
	}
	return conn.Send(&wire.Msg{T: wire.TRules, Rules: &r})
}

type fatalError struct{ msg string }

func (e fatalError) Error() string { return e.msg }

// connect dials, sends hello and waits for ready or error.
func (c *Client) connect(ctx context.Context) (*wire.Conn, *wire.Msg, error) {
	conn, err := wire.Dial(ctx, c.cfg.RelayURL, http.Header{"User-Agent": {"Volley/" + c.cfg.Version}})
	if err != nil {
		return nil, nil, fmt.Errorf("cannot reach the relay: %w", err)
	}
	c.mu.Lock()
	rules := c.rules
	c.mu.Unlock()
	if err := conn.Send(&wire.Msg{T: wire.THello, Token: c.cfg.Token, Name: c.cfg.Name, Version: c.cfg.Version, Rules: &rules}); err != nil {
		conn.Close()
		return nil, nil, err
	}
	conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	for {
		m, err := conn.Recv()
		if err != nil {
			conn.Close()
			return nil, nil, fmt.Errorf("relay closed during setup: %w", err)
		}
		switch m.T {
		case wire.TError:
			conn.Close()
			if m.Fatal {
				return nil, nil, fatalError{m.Message}
			}
			return nil, nil, errors.New(m.Message)
		case wire.TReady:
			conn.SetReadDeadline(time.Time{})
			return conn, m, nil
		}
	}
}

func (c *Client) applyReady(conn *wire.Conn, m *wire.Msg) {
	c.mu.Lock()
	c.conn = conn
	c.maxBody, c.maxSec = 0, 0
	if m.Limits != nil {
		c.maxBody = int64(m.Limits.MaxBodyMB) << 20
		if m.Limits.MaxBodyMB < 0 {
			c.maxBody = 1 << 30
		}
		c.maxSec = m.Limits.MaxTimeoutSec
	}
	c.mu.Unlock()
	c.setStatus(func(s *models.TunnelStatus) {
		s.State, s.Name, s.URL, s.Error = StateOnline, m.Name, m.URL, ""
		s.Since = time.Now().UnixMilli()
	})
	if c.cb.OnReady != nil {
		c.cb.OnReady(m)
	}
}

func (c *Client) run(ctx context.Context, conn *wire.Conn) {
	defer close(c.done)
	backoff := time.Second
	for {
		err := c.serve(ctx, conn)
		conn.Close()
		c.mu.Lock()
		c.conn = nil
		c.mu.Unlock()
		if ctx.Err() != nil {
			return
		}
		var fe fatalError
		if errors.As(err, &fe) {
			c.setStatus(func(s *models.TunnelStatus) { s.State = StateError; s.Error = fe.msg; s.URL = "" })
			return
		}
		// Keep the same name when reconnecting so the URL does not change.
		c.mu.Lock()
		if c.status.Name != "" {
			c.cfg.Name = c.status.Name
		}
		c.mu.Unlock()
		for {
			c.setStatus(func(s *models.TunnelStatus) { s.State = StateReconnecting; s.Error = errText(err) })
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
			}
			var ready *wire.Msg
			var cerr error
			conn, ready, cerr = c.connect(ctx)
			if cerr == nil {
				backoff = time.Second
				c.applyReady(conn, ready)
				break
			}
			if errors.As(cerr, &fe) {
				c.setStatus(func(s *models.TunnelStatus) { s.State = StateError; s.Error = fe.msg; s.URL = "" })
				return
			}
			err = cerr
			if backoff < 30*time.Second {
				backoff *= 2
			}
		}
	}
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// serve reads messages until the connection ends.
func (c *Client) serve(ctx context.Context, conn *wire.Conn) error {
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if conn.Ping() != nil {
					return
				}
			}
		}
	}()
	conn.IdleTimeout = 90 * time.Second
	for {
		m, err := conn.Recv()
		if err != nil {
			return err
		}
		switch m.T {
		case wire.TReq:
			c.sem <- struct{}{}
			go func(m *wire.Msg) {
				defer func() { <-c.sem }()
				c.handle(ctx, conn, m)
			}(m)
		case wire.TLog:
			if c.cb.OnLog != nil {
				c.cb.OnLog(models.TunnelLog{Time: time.Now().UnixMilli(), Method: m.Method, Path: m.Path, Status: m.Status, RemoteIP: m.RemoteIP, Blocked: true, Error: m.Message})
			}
		case wire.TError:
			if m.Fatal {
				return fatalError{m.Message}
			}
			return errors.New(m.Message)
		case wire.TPing:
			_ = conn.Send(&wire.Msg{T: wire.TPong})
		}
	}
}

// target builds the local URL and refuses anything that would leave the port.
func (c *Client) target(path string) (string, error) {
	if !strings.HasPrefix(path, "/") {
		return "", errors.New("bad path")
	}
	addr := net.JoinHostPort(c.cfg.LocalHost, strconv.Itoa(c.cfg.Port))
	full := "http://" + addr + path
	u, err := url.Parse(full)
	if err != nil || u.Host != addr {
		return "", errors.New("bad path")
	}
	return full, nil
}

func (c *Client) handle(ctx context.Context, conn *wire.Conn, m *wire.Msg) {
	start := time.Now()
	c.mu.Lock()
	rules := c.rules
	maxBody, maxSec := c.maxBody, c.maxSec
	c.mu.Unlock()

	reply := func(status int, hdr map[string][]string, body []byte, errMsg string) {
		c.requests.Add(1)
		c.bytesIn.Add(int64(len(m.Body)))
		c.bytesOut.Add(int64(len(body)))
		if c.cb.OnLog != nil {
			c.cb.OnLog(models.TunnelLog{
				Time: start.UnixMilli(), Method: m.Method, Path: m.Path, Status: status,
				DurationMs: float64(time.Since(start).Microseconds()) / 1000,
				BytesIn:    int64(len(m.Body)), BytesOut: int64(len(body)), RemoteIP: m.RemoteIP, Error: errMsg,
			})
		}
		_ = conn.Send(&wire.Msg{T: wire.TRes, ID: m.ID, Status: status, Headers: hdr, Body: body, Message: errMsg})
	}

	target, err := c.target(m.Path)
	if err != nil {
		reply(400, nil, []byte("bad request path"), err.Error())
		return
	}
	timeout := time.Duration(rules.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if maxSec > 0 && timeout > time.Duration(maxSec)*time.Second {
		timeout = time.Duration(maxSec) * time.Second
	}
	rctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(rctx, m.Method, target, bytes.NewReader(m.Body))
	if err != nil {
		reply(400, nil, []byte("bad request"), err.Error())
		return
	}
	for k, vs := range m.Headers {
		if wire.HopByHop[strings.ToLower(k)] || strings.EqualFold(k, "host") {
			continue
		}
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	for _, name := range rules.RemoveHeaders {
		req.Header.Del(name)
	}
	for _, kv := range rules.AddHeaders {
		if kv.Enabled && kv.Key != "" {
			req.Header.Set(kv.Key, kv.Value)
		}
	}
	if rules.UserAgent != "" {
		req.Header.Set("User-Agent", rules.UserAgent)
	}
	if rules.HostHeader != "" {
		req.Host = rules.HostHeader
	}
	if len(m.Body) > 0 {
		req.ContentLength = int64(len(m.Body))
	}

	resp, err := c.http.Do(req)
	if err != nil {
		status, msg := 502, "Volley could not reach your local server on port "+strconv.Itoa(c.cfg.Port)+". Is it running?"
		if errors.Is(err, context.DeadlineExceeded) {
			status, msg = 504, "Your local server did not answer within "+timeout.String()+"."
		}
		reply(status, map[string][]string{"Content-Type": {"text/plain; charset=utf-8"}}, []byte(msg), err.Error())
		return
	}
	defer resp.Body.Close()
	limit := maxBody
	if limit <= 0 {
		limit = 10 << 20
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		reply(502, map[string][]string{"Content-Type": {"text/plain; charset=utf-8"}}, []byte("the local server broke the connection"), err.Error())
		return
	}
	if int64(len(body)) > limit {
		reply(502, map[string][]string{"Content-Type": {"text/plain; charset=utf-8"}}, []byte("the response is larger than your plan allows through a tunnel"), "response too large")
		return
	}
	hdr := make(map[string][]string, len(resp.Header))
	for k, vs := range resp.Header {
		if wire.HopByHop[strings.ToLower(k)] || strings.EqualFold(k, "content-length") {
			continue
		}
		hdr[k] = vs
	}
	reply(resp.StatusCode, hdr, body, "")
}
