package protocols

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"volley/backend/httpengine"
	"volley/backend/models"
)

// wsServer is a tiny WebSocket server: echoes messages, answers "ping-me"
// with a ping frame, and sends a fragmented message for "fragment".
func wsServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test") != "yes" {
			http.Error(w, "missing header", http.StatusForbidden)
			return
		}
		hj := w.(http.Hijacker)
		conn, rw, err := hj.Hijack()
		if err != nil {
			return
		}
		defer conn.Close()
		sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + wsGUID))
		_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
			base64.StdEncoding.EncodeToString(sum[:]) + "\r\n\r\n")
		_ = rw.Flush()
		c := &wsConn{conn: conn, br: bufio.NewReader(rw), mask: false}
		for {
			fin, op, payload, err := c.readFrame()
			if err != nil {
				return
			}
			_ = fin
			switch op {
			case opClose:
				_ = c.writeFrame(opClose, payload)
				return
			case opText, opBinary:
				switch string(payload) {
				case "ping-me":
					_ = c.writeFrame(opPing, []byte("x"))
					_ = c.writeFrame(opText, []byte("after-ping"))
				case "fragment":
					// text frame without FIN, then a final continuation.
					_, _ = conn.Write([]byte{opText, 3, 'a', 'b', 'c'})
					_, _ = conn.Write([]byte{0x80 | opContinuation, 3, 'd', 'e', 'f'})
				default:
					_ = c.writeFrame(op, payload)
				}
			}
		}
	}))
}

type collector struct {
	mu sync.Mutex
	ev []models.StreamEvent
}

func (c *collector) add(e models.StreamEvent) { c.mu.Lock(); c.ev = append(c.ev, e); c.mu.Unlock() }

func (c *collector) wait(t *testing.T, pred func(models.StreamEvent) bool) models.StreamEvent {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		for _, e := range c.ev {
			if pred(e) {
				c.mu.Unlock()
				return e
			}
		}
		c.mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for event; got %+v", c.ev)
	return models.StreamEvent{}
}

func opts() httpengine.Options {
	return httpengine.OptionsFromSettings(models.DefaultSettings("."), models.RequestSettings{}, nil)
}

func TestWebSocketSession(t *testing.T) {
	srv := wsServer(t)
	defer srv.Close()
	col := &collector{}
	hub := NewHub(col.add)
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/chat?x=1"
	if err := hub.WSConnect("s1", Spec{URL: url, Opts: opts(),
		Headers: []models.KeyValue{{Key: "X-Test", Value: "yes", Enabled: true}}}); err != nil {
		t.Fatal(err)
	}
	col.wait(t, func(e models.StreamEvent) bool { return e.Type == "open" })

	if err := hub.WSSend("s1", "hello", false); err != nil {
		t.Fatal(err)
	}
	e := col.wait(t, func(e models.StreamEvent) bool { return e.Type == "message" && e.Data == "hello" })
	if e.Direction != "in" || e.Binary {
		t.Fatalf("%+v", e)
	}

	if err := hub.WSSend("s1", "0xdeadbeef", true); err != nil {
		t.Fatal(err)
	}
	col.wait(t, func(e models.StreamEvent) bool {
		return e.Type == "message" && e.Binary && e.Data == base64.StdEncoding.EncodeToString([]byte{0xde, 0xad, 0xbe, 0xef})
	})

	_ = hub.WSSend("s1", "ping-me", false)
	col.wait(t, func(e models.StreamEvent) bool { return e.Data == "after-ping" })
	_ = hub.WSSend("s1", "fragment", false)
	col.wait(t, func(e models.StreamEvent) bool { return e.Data == "abcdef" })

	big := strings.Repeat("x", 70000)
	_ = hub.WSSend("s1", big, false)
	col.wait(t, func(e models.StreamEvent) bool { return len(e.Data) == 70000 })

	hub.WSClose("s1")
	col.wait(t, func(e models.StreamEvent) bool { return e.Type == "close" })
	if err := hub.WSSend("s1", "late", false); err == nil {
		t.Fatal("send after close must fail")
	}
}

func TestWebSocketHandshakeFailure(t *testing.T) {
	srv := wsServer(t)
	defer srv.Close()
	col := &collector{}
	hub := NewHub(col.add)
	_ = hub.WSConnect("s2", Spec{URL: "ws" + strings.TrimPrefix(srv.URL, "http"), Opts: opts()})
	e := col.wait(t, func(e models.StreamEvent) bool { return e.Type == "error" })
	if !strings.Contains(e.Error, "403") {
		t.Fatalf("error: %q", e.Error)
	}
	col.wait(t, func(e models.StreamEvent) bool { return e.Type == "close" })

	col2 := &collector{}
	hub2 := NewHub(col2.add)
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	ln.Close()
	_ = hub2.WSConnect("s3", Spec{URL: "ws://" + addr, Opts: opts()})
	col2.wait(t, func(e models.StreamEvent) bool { return e.Type == "error" })
}

func TestSSESession(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		_, _ = w.Write([]byte(": comment\n\ndata: one\n\nevent: tick\nid: 7\ndata: a\ndata: b\n\n"))
		fl.Flush()
		<-r.Context().Done()
	}))
	defer srv.Close()
	col := &collector{}
	hub := NewHub(col.add)
	_ = hub.SSEConnect("e1", Spec{URL: srv.URL, Opts: opts()})
	col.wait(t, func(e models.StreamEvent) bool { return e.Type == "open" })
	m := col.wait(t, func(e models.StreamEvent) bool { return e.Type == "message" && e.Data == "one" })
	if m.Event != "message" {
		t.Fatalf("default event name: %+v", m)
	}
	tick := col.wait(t, func(e models.StreamEvent) bool { return e.Event == "tick" })
	if tick.Data != "a\nb" || tick.LastID != "7" {
		t.Fatalf("tick: %+v", tick)
	}
	hub.SSEClose("e1")
	col.wait(t, func(e models.StreamEvent) bool { return e.Type == "close" })
}

func TestSSEBadStatusAndDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusUnauthorized)
	}))
	defer srv.Close()
	col := &collector{}
	_ = NewHub(col.add).SSEConnect("e2", Spec{URL: srv.URL, Opts: opts()})
	e := col.wait(t, func(e models.StreamEvent) bool { return e.Type == "error" })
	if !strings.Contains(e.Error, "401") {
		t.Fatalf("%q", e.Error)
	}

	for in, want := range map[string]string{"0xAB cd": "abcd", "deadbeef": "deadbeef", "3q2+7w==": "deadbeef"} {
		b, err := decodeBinary(in)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		got := ""
		for _, x := range b {
			got += string("0123456789abcdef"[x>>4]) + string("0123456789abcdef"[x&15])
		}
		if got != want {
			t.Fatalf("%q decoded to %s, want %s", in, got, want)
		}
	}
	if _, err := decodeBinary("!!!"); err == nil {
		t.Fatal("expected decode error")
	}
}
