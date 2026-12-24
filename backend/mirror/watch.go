package mirror

// Watch mode reads loopback packets for one port, rebuilds each TCP stream and
// parses the HTTP inside. The app being watched is not touched.

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

const (
	replayMark = "X-Volley-Replay" // lets the watcher skip its own replays
	maxQueued  = 8 << 20
	maxPending = 256
)

// sniffer yields IP packets. next returns (nil, nil) when nothing arrived yet.
type sniffer interface {
	next() ([]byte, error)
	close()
}

type segment struct {
	src, dst         string
	srcPort, dstPort int
	seq              uint32
	syn, fin, rst    bool
	data             []byte
}

// decode reads an IPv4 or IPv6 packet carrying TCP.
func decode(p []byte) (s segment, ok bool) {
	if len(p) < 20 {
		return s, false
	}
	var tcp []byte
	switch p[0] >> 4 {
	case 4:
		ihl, total := int(p[0]&15)*4, int(binary.BigEndian.Uint16(p[2:]))
		if total == 0 || total > len(p) { // zero with segmentation offload
			total = len(p)
		}
		if p[9] != 6 || ihl < 20 || total < ihl {
			return s, false
		}
		s.src, s.dst, tcp = net.IP(p[12:16]).String(), net.IP(p[16:20]).String(), p[ihl:total]
	case 6:
		if len(p) < 40 || p[6] != 6 {
			return s, false
		}
		end := 40 + int(binary.BigEndian.Uint16(p[4:]))
		if end == 40 || end > len(p) {
			end = len(p)
		}
		s.src, s.dst, tcp = net.IP(p[8:24]).String(), net.IP(p[24:40]).String(), p[40:end]
	default:
		return s, false
	}
	if len(tcp) < 20 {
		return s, false
	}
	off := int(tcp[12]>>4) * 4
	if off < 20 || off > len(tcp) {
		return s, false
	}
	s.srcPort, s.dstPort = int(binary.BigEndian.Uint16(tcp)), int(binary.BigEndian.Uint16(tcp[2:]))
	s.seq = binary.BigEndian.Uint32(tcp[4:])
	s.fin, s.syn, s.rst = tcp[13]&1 != 0, tcp[13]&2 != 0, tcp[13]&4 != 0
	s.data = tcp[off:]
	return s, true
}

// stream is one direction of a connection: ordered bytes that can be read
// while packets are still arriving. Writing never blocks the capture loop.
type stream struct {
	mu      sync.Mutex
	cond    *sync.Cond
	buf     bytes.Buffer
	closed  bool
	next    uint32
	synced  bool
	pending map[uint32][]byte
}

func newStream() *stream {
	s := &stream{pending: map[uint32][]byte{}}
	s.cond = sync.NewCond(&s.mu)
	return s
}

// add places a segment in order, dropping retransmitted bytes.
func (s *stream) add(seq uint32, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(data) == 0 || s.closed {
		return
	}
	if !s.synced {
		s.next, s.synced = seq, true
	}
	if old := s.pending[seq]; len(data) > len(old) {
		s.pending[seq] = bytes.Clone(data)
	}
	for moved := true; moved; {
		moved = false
		for at, d := range s.pending {
			behind := int32(s.next - at) // handles sequence wrap-around
			if behind < 0 {
				continue
			}
			delete(s.pending, at)
			if int(behind) < len(d) {
				s.buf.Write(d[behind:])
				s.next += uint32(len(d) - int(behind))
				moved = true
			}
		}
	}
	// A lost packet or a reader far behind: give up on this connection.
	if len(s.pending) > maxPending || s.buf.Len() > maxQueued {
		s.closed = true
	}
	s.cond.Broadcast()
}

func (s *stream) Read(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for s.buf.Len() == 0 && !s.closed {
		s.cond.Wait()
	}
	return s.buf.Read(p) // io.EOF once closed and drained
}

func (s *stream) close() {
	s.mu.Lock()
	s.closed = true
	s.cond.Broadcast()
	s.mu.Unlock()
}

type conn struct{ up, down *stream } // to the service, and back

func (c *conn) close() { c.up.close(); c.down.close() }

func looksLikeRequest(b []byte) bool {
	for _, m := range []string{"GET ", "POST ", "PUT ", "PATCH ", "DELETE ", "HEAD ", "OPTIONS "} {
		if bytes.HasPrefix(b, []byte(m)) {
			return true
		}
	}
	return false
}

// watch consumes packets until stop is closed or capture fails.
func (m *Mirror) watch(sn sniffer, port int, stop <-chan struct{}) {
	conns := map[string]*conn{}
	var wg sync.WaitGroup
	defer func() {
		for _, c := range conns {
			c.close()
		}
		wg.Wait()
		sn.close()
	}()
	open := func(key, client string) *conn {
		c := &conn{newStream(), newStream()}
		conns[key] = c
		wg.Add(1)
		go func() {
			defer wg.Done()
			m.parse(c, port, client)
		}()
		return c
	}
	for {
		select {
		case <-stop:
			return
		default:
		}
		packet, err := sn.next()
		if err != nil {
			m.mu.Lock()
			m.status.Error = "capture stopped: " + err.Error()
			m.status.Running = false
			m.mu.Unlock()
			return
		}
		s, ok := decode(packet)
		if !ok || (s.srcPort != port && s.dstPort != port) {
			continue
		}
		toService := s.dstPort == port
		client := net.JoinHostPort(s.src, strconv.Itoa(s.srcPort))
		if !toService {
			client = net.JoinHostPort(s.dst, strconv.Itoa(s.dstPort))
		}
		c := conns[client]
		if toService && s.syn {
			// A new connection. Loopback can deliver the same SYN twice.
			if c != nil && c.up.synced && c.up.next == s.seq+1 {
				continue
			}
			if c != nil {
				c.close()
			}
			c = open(client, client)
			c.up.next, c.up.synced = s.seq+1, true
			continue
		}
		if c == nil {
			// Join a keep-alive connection at its next request.
			if !toService || !looksLikeRequest(s.data) {
				continue
			}
			c = open(client, client)
		}
		switch {
		case toService:
			c.up.add(s.seq, s.data)
		case s.syn:
			c.down.mu.Lock()
			c.down.next, c.down.synced = s.seq+1, true
			c.down.mu.Unlock()
		case c.down.synced || bytes.HasPrefix(s.data, []byte("HTTP/")):
			c.down.add(s.seq, s.data)
		}
		if s.rst {
			c.close()
			delete(conns, client)
		} else if s.fin {
			if toService {
				c.up.close()
			} else {
				c.down.close()
			}
		}
	}
}

// parse turns the two byte streams of one connection into entries.
func (m *Mirror) parse(c *conn, port int, client string) {
	defer c.close()
	up, down := bufio.NewReader(c.up), bufio.NewReader(c.down)
	for {
		req, err := http.ReadRequest(up)
		if err != nil {
			return // closed, or not plain HTTP (TLS, for example)
		}
		start := time.Now()
		ours := req.Header.Get(replayMark) != ""
		req.Header.Del(replayMark)
		headers := req.Header.Clone()
		headers.Set("Host", req.Host)
		var e *Entry
		if !ours {
			e = &Entry{
				Time: start.UnixMilli(), Client: client, Method: req.Method,
				URI: req.URL.RequestURI(), Proto: req.Proto,
				target:  localTarget(port),
				Request: Message{Headers: headerList(headers)},
			}
			m.add(e)
		}
		var sent capture
		_, bodyErr := io.Copy(&sent, req.Body)
		if e != nil {
			m.update(e, func() {
				e.Request = sent.message(headers)
				e.reqBody = bytes.Clone(sent.buf.Bytes())
				e.Request.Truncated = e.Request.Truncated || bodyErr != nil
			})
		}

		res, err := http.ReadResponse(down, req)
		for err == nil && res.StatusCode < 200 && res.StatusCode != http.StatusSwitchingProtocols {
			res, err = http.ReadResponse(down, req) // skip 100 Continue
		}
		wait := ms(start)
		var got capture
		var status int
		var resHeaders http.Header
		if err == nil {
			status, resHeaders = res.StatusCode, res.Header
			if status != http.StatusSwitchingProtocols {
				_, err = io.Copy(&got, res.Body)
			}
		}
		if e != nil {
			m.update(e, func() {
				e.Response = readable(got, resHeaders)
				e.Status, e.WaitMs, e.TotalMs, e.Done = status, wait, ms(start), true
				if err != nil {
					e.Error = "the connection closed before the full response was seen"
				}
			})
		}
		if err != nil || status == http.StatusSwitchingProtocols || req.Close || res.Close {
			return
		}
	}
}

// readable unpacks a gzip or deflate body so it can be shown. Brotli and zstd
// are not in the standard library, so those show as binary.
func readable(c capture, h http.Header) Message {
	var (
		r   io.Reader
		err = errors.New("plain")
	)
	switch h.Get("Content-Encoding") {
	case "gzip":
		r, err = gzip.NewReader(bytes.NewReader(c.buf.Bytes()))
	case "deflate":
		r, err = zlib.NewReader(bytes.NewReader(c.buf.Bytes()))
	}
	if err != nil {
		return c.message(h)
	}
	var out capture
	_, _ = io.Copy(&out, io.LimitReader(r, 8<<20)) // partial output is still useful
	return out.message(h)
}
