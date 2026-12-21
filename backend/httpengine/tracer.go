package httpengine

import (
	"crypto/tls"
	"net/http/httptrace"
	"sync"
	"time"

	"volley/backend/models"
)

// tracer collects httptrace events. Phase durations are summed across
// redirect hops and parallel dial attempts.
type tracer struct {
	mu         sync.Mutex
	dnsStart   time.Time
	dns        time.Duration
	connStarts map[string]time.Time
	connect    time.Duration
	tlsStart   time.Time
	tls        time.Duration
	gotConn    time.Time
	wroteReq   time.Time
	firstByte  time.Time
	send       time.Duration
	wait       time.Duration
	remoteAddr string
	reused     bool
}

func newTracer() *tracer { return &tracer{connStarts: map[string]time.Time{}} }

func (t *tracer) clientTrace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		DNSStart: func(httptrace.DNSStartInfo) {
			t.mu.Lock()
			t.dnsStart = time.Now()
			t.mu.Unlock()
		},
		DNSDone: func(httptrace.DNSDoneInfo) {
			t.mu.Lock()
			if !t.dnsStart.IsZero() {
				t.dns += time.Since(t.dnsStart)
				t.dnsStart = time.Time{}
			}
			t.mu.Unlock()
		},
		ConnectStart: func(network, addr string) {
			t.mu.Lock()
			t.connStarts[network+"|"+addr] = time.Now()
			t.mu.Unlock()
		},
		ConnectDone: func(network, addr string, err error) {
			t.mu.Lock()
			key := network + "|" + addr
			if s, ok := t.connStarts[key]; ok {
				if err == nil {
					t.connect += time.Since(s)
				}
				delete(t.connStarts, key)
			}
			t.mu.Unlock()
		},
		TLSHandshakeStart: func() {
			t.mu.Lock()
			t.tlsStart = time.Now()
			t.mu.Unlock()
		},
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			t.mu.Lock()
			if !t.tlsStart.IsZero() {
				if err == nil {
					t.tls += time.Since(t.tlsStart)
				}
				t.tlsStart = time.Time{}
			}
			t.mu.Unlock()
		},
		GotConn: func(info httptrace.GotConnInfo) {
			t.mu.Lock()
			t.gotConn = time.Now()
			t.reused = info.Reused
			if info.Conn != nil {
				t.remoteAddr = info.Conn.RemoteAddr().String()
			}
			t.mu.Unlock()
		},
		WroteRequest: func(httptrace.WroteRequestInfo) {
			t.mu.Lock()
			now := time.Now()
			if !t.gotConn.IsZero() {
				t.send += now.Sub(t.gotConn)
			}
			t.wroteReq = now
			t.mu.Unlock()
		},
		GotFirstResponseByte: func() {
			t.mu.Lock()
			now := time.Now()
			if !t.wroteReq.IsZero() {
				t.wait += now.Sub(t.wroteReq)
			}
			t.firstByte = now
			t.mu.Unlock()
		},
	}
}

func ms(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// timing converts the collected events into a models.Timing.
func (t *tracer) timing(start, end time.Time) models.Timing {
	t.mu.Lock()
	defer t.mu.Unlock()
	tm := models.Timing{
		DNS:   ms(t.dns),
		TCP:   ms(t.connect),
		TLS:   ms(t.tls),
		Send:  ms(t.send),
		Wait:  ms(t.wait),
		Total: ms(end.Sub(start)),
	}
	if !t.firstByte.IsZero() {
		tm.Download = ms(end.Sub(t.firstByte))
	}
	return tm
}
