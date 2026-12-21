package protocols

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"volley/backend/httpengine"
	"volley/backend/models"
)

// Spec describes one connection.
type Spec struct {
	URL     string
	Headers []models.KeyValue
	Opts    httpengine.Options
}

type session struct {
	protocol string
	cancel   context.CancelFunc
	mu       sync.Mutex
	ws       *wsConn
}

// Hub manages the live WebSocket and SSE sessions of the application. All
// activity is reported through the emit callback as StreamEvents.
type Hub struct {
	mu       sync.Mutex
	sessions map[string]*session
	emit     func(models.StreamEvent)
}

// NewHub creates a hub. emit must be safe to call from several goroutines.
func NewHub(emit func(models.StreamEvent)) *Hub {
	return &Hub{sessions: map[string]*session{}, emit: emit}
}

func (h *Hub) send(e models.StreamEvent) {
	if e.Time == 0 {
		e.Time = time.Now().UnixMilli()
	}
	if h.emit != nil {
		h.emit(e)
	}
}

func (h *Hub) replace(id string, s *session) {
	h.mu.Lock()
	old := h.sessions[id]
	h.sessions[id] = s
	h.mu.Unlock()
	if old != nil {
		old.cancel()
	}
}

func (h *Hub) remove(id string, s *session) {
	h.mu.Lock()
	if h.sessions[id] == s {
		delete(h.sessions, id)
	}
	h.mu.Unlock()
}

func (h *Hub) get(id string) *session {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sessions[id]
}

func toHeader(hs []models.KeyValue) http.Header {
	out := http.Header{}
	for _, kv := range hs {
		if kv.Enabled && strings.TrimSpace(kv.Key) != "" {
			out.Add(strings.TrimSpace(kv.Key), kv.Value)
		}
	}
	return out
}

// WSConnect starts a WebSocket session in the background. It returns
// immediately; the outcome arrives as "open" or "error" plus "close" events.
func (h *Hub) WSConnect(id string, spec Spec) error {
	if strings.TrimSpace(spec.URL) == "" {
		return errors.New("enter a WebSocket URL (ws:// or wss://)")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &session{protocol: "ws", cancel: cancel}
	h.replace(id, s)
	go h.runWS(ctx, id, s, spec)
	return nil
}

func (h *Hub) runWS(ctx context.Context, id string, s *session, spec Spec) {
	defer h.remove(id, s)
	defer s.cancel()
	tlsCfg, err := httpengine.TLSConfig(spec.Opts)
	if err != nil {
		h.send(models.StreamEvent{ID: id, Protocol: "ws", Type: "error", Error: err.Error()})
		h.send(models.StreamEvent{ID: id, Protocol: "ws", Type: "close"})
		return
	}
	timeout := spec.Opts.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	conn, _, err := dialWS(ctx, spec.URL, toHeader(spec.Headers), tlsCfg, timeout)
	if err != nil {
		if ctx.Err() == nil {
			h.send(models.StreamEvent{ID: id, Protocol: "ws", Type: "error", Error: err.Error()})
		}
		h.send(models.StreamEvent{ID: id, Protocol: "ws", Type: "close"})
		return
	}
	s.mu.Lock()
	s.ws = conn
	s.mu.Unlock()
	stop := context.AfterFunc(ctx, func() { conn.close() })
	defer stop()
	h.send(models.StreamEvent{ID: id, Protocol: "ws", Type: "open"})

	for {
		msg, err := conn.readMessage()
		if err != nil {
			ev := models.StreamEvent{ID: id, Protocol: "ws", Type: "close"}
			if ctx.Err() == nil && !errors.Is(err, io.EOF) {
				ev.Error = err.Error()
			}
			_ = conn.conn.Close()
			h.send(ev)
			return
		}
		ev := models.StreamEvent{ID: id, Protocol: "ws", Type: "message", Direction: "in", Binary: msg.binary}
		if msg.binary {
			ev.Data = base64.StdEncoding.EncodeToString(msg.data)
		} else {
			ev.Data = string(msg.data)
		}
		h.send(ev)
	}
}

var hexOnly = regexp.MustCompile(`^[0-9a-fA-F]+$`)

// decodeBinary accepts a payload typed as hex (optionally 0x prefixed, with
// spaces) or base64. A string made only of hex digits is read as hex.
func decodeBinary(s string) ([]byte, error) {
	clean := strings.Join(strings.Fields(s), "")
	if clean == "" {
		return nil, errors.New("the binary payload is empty")
	}
	hexStr := strings.TrimPrefix(strings.TrimPrefix(clean, "0x"), "0X")
	if hexStr != clean || (hexOnly.MatchString(clean) && len(clean)%2 == 0) {
		b, err := hex.DecodeString(hexStr)
		if err != nil {
			return nil, errors.New("invalid hex payload")
		}
		return b, nil
	}
	b, err := base64.StdEncoding.DecodeString(clean)
	if err != nil {
		if b2, err2 := base64.RawStdEncoding.DecodeString(clean); err2 == nil {
			return b2, nil
		}
		return nil, errors.New("binary payload must be hex or base64")
	}
	return b, nil
}

// WSSend sends a text message, or a binary one when binaryMsg is set (the
// message is then hex or base64).
func (h *Hub) WSSend(id, msg string, binaryMsg bool) error {
	s := h.get(id)
	if s == nil || s.protocol != "ws" {
		return errors.New("not connected")
	}
	s.mu.Lock()
	conn := s.ws
	s.mu.Unlock()
	if conn == nil {
		return errors.New("not connected yet")
	}
	data := []byte(msg)
	if binaryMsg {
		var err error
		if data, err = decodeBinary(msg); err != nil {
			return err
		}
	}
	return conn.writeMessage(binaryMsg, data)
}

// WSClose ends a WebSocket session.
func (h *Hub) WSClose(id string) {
	if s := h.get(id); s != nil && s.protocol == "ws" {
		s.cancel()
	}
}

// SSEConnect starts a Server-Sent Events session in the background.
func (h *Hub) SSEConnect(id string, spec Spec) error {
	if strings.TrimSpace(spec.URL) == "" {
		return errors.New("enter a URL")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &session{protocol: "sse", cancel: cancel}
	h.replace(id, s)
	go h.runSSE(ctx, id, s, spec)
	return nil
}

func (h *Hub) fail(id, proto string, err error) {
	h.send(models.StreamEvent{ID: id, Protocol: proto, Type: "error", Error: err.Error()})
	h.send(models.StreamEvent{ID: id, Protocol: proto, Type: "close"})
}

func (h *Hub) runSSE(ctx context.Context, id string, s *session, spec Spec) {
	defer h.remove(id, s)
	defer s.cancel()
	opts := spec.Opts
	tr, err := httpengine.NewTransport(opts)
	if err != nil {
		h.fail(id, "sse", err)
		return
	}
	defer tr.CloseIdleConnections()
	if opts.Timeout > 0 {
		tr.ResponseHeaderTimeout = opts.Timeout
	}
	client := &http.Client{Transport: tr, Jar: opts.Jar}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, httpengine.NormalizeURL(spec.URL), nil)
	if err != nil {
		h.fail(id, "sse", err)
		return
	}
	req.Header = toHeader(spec.Headers)
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "text/event-stream")
	}
	if req.Header.Get("Cache-Control") == "" {
		req.Header.Set("Cache-Control", "no-cache")
	}
	if req.Header.Get("User-Agent") == "" && opts.UserAgent != "" {
		req.Header.Set("User-Agent", opts.UserAgent)
	}
	res, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			h.send(models.StreamEvent{ID: id, Protocol: "sse", Type: "close"})
			return
		}
		h.fail(id, "sse", err)
		return
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		snippet, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		msg := fmt.Sprintf("server answered HTTP %s", res.Status)
		if t := strings.TrimSpace(string(snippet)); t != "" {
			msg += ": " + t
		}
		h.fail(id, "sse", errors.New(msg))
		return
	}
	h.send(models.StreamEvent{ID: id, Protocol: "sse", Type: "open", Data: res.Header.Get("Content-Type")})

	err = readSSE(res.Body, func(ev models.StreamEvent) {
		ev.ID, ev.Protocol, ev.Type, ev.Direction = id, "sse", "message", "in"
		h.send(ev)
	})
	end := models.StreamEvent{ID: id, Protocol: "sse", Type: "close"}
	if err != nil && ctx.Err() == nil && !errors.Is(err, io.EOF) {
		end.Error = err.Error()
	}
	h.send(end)
}

// SSEClose ends an SSE session.
func (h *Hub) SSEClose(id string) {
	if s := h.get(id); s != nil && s.protocol == "sse" {
		s.cancel()
	}
}

// CloseAll ends every session (used on shutdown).
func (h *Hub) CloseAll() {
	h.mu.Lock()
	all := make([]*session, 0, len(h.sessions))
	for _, s := range h.sessions {
		all = append(all, s)
	}
	h.mu.Unlock()
	for _, s := range all {
		s.cancel()
	}
}

// readSSE parses an event stream and calls dispatch for every event.
func readSSE(r io.Reader, dispatch func(models.StreamEvent)) error {
	br := bufio.NewReaderSize(r, 64*1024)
	var event, lastID string
	var data []string
	flush := func() {
		if len(data) == 0 && event == "" {
			return
		}
		name := event
		if name == "" {
			name = "message"
		}
		dispatch(models.StreamEvent{Event: name, Data: strings.Join(data, "\n"), LastID: lastID})
		event, data = "", nil
	}
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case line == "":
				flush()
			case strings.HasPrefix(line, ":"):
			default:
				field, value, _ := strings.Cut(line, ":")
				value = strings.TrimPrefix(value, " ")
				switch field {
				case "event":
					event = value
				case "data":
					data = append(data, value)
				case "id":
					if !strings.Contains(value, "\x00") {
						lastID = value
					}
				}
			}
		}
		if err != nil {
			flush()
			return err
		}
	}
}
