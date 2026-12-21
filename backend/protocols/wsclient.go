// Package protocols implements the streaming request kinds: WebSocket and
// Server-Sent Events. The WebSocket client is a small RFC 6455
// implementation on top of the standard library (no third party packages).
package protocols

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"volley/backend/httpengine"
)

const (
	opContinuation = 0x0
	opText         = 0x1
	opBinary       = 0x2
	opClose        = 0x8
	opPing         = 0x9
	opPong         = 0xA

	wsGUID         = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	maxMessageSize = 32 << 20
)

type wsConn struct {
	conn net.Conn
	br   *bufio.Reader
	wmu  sync.Mutex
	mask bool // client side: mask outgoing frames
}

// dialWS opens a WebSocket connection. The returned response is the HTTP
// handshake response (useful for error reporting).
func dialWS(ctx context.Context, rawURL string, headers http.Header, tlsCfg *tls.Config, timeout time.Duration) (*wsConn, *http.Response, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, err
	}
	secure := false
	switch strings.ToLower(u.Scheme) {
	case "ws", "http":
	case "wss", "https":
		secure = true
	default:
		return nil, nil, fmt.Errorf("unsupported scheme %q: use ws:// or wss://", u.Scheme)
	}
	host := u.Host
	if u.Port() == "" {
		if secure {
			host = net.JoinHostPort(u.Hostname(), "443")
		} else {
			host = net.JoinHostPort(u.Hostname(), "80")
		}
	}
	d := &net.Dialer{Timeout: timeout}
	raw, err := httpengine.DialContext(d)(ctx, "tcp", host)
	if err != nil {
		return nil, nil, err
	}
	var conn net.Conn = raw
	if secure {
		cfg := tlsCfg
		if cfg == nil {
			cfg = &tls.Config{}
		} else {
			cfg = cfg.Clone()
		}
		if cfg.ServerName == "" {
			cfg.ServerName = u.Hostname()
		}
		tc := tls.Client(raw, cfg)
		hctx := ctx
		if timeout > 0 {
			var cancel context.CancelFunc
			hctx, cancel = context.WithTimeout(ctx, timeout)
			defer cancel()
		}
		if err := tc.HandshakeContext(hctx); err != nil {
			raw.Close()
			return nil, nil, err
		}
		conn = tc
	}

	keyBytes := make([]byte, 16)
	_, _ = rand.Read(keyBytes)
	key := base64.StdEncoding.EncodeToString(keyBytes)

	path := u.RequestURI()
	if path == "" {
		path = "/"
	}
	req := &http.Request{
		Method: http.MethodGet, URL: &url.URL{Opaque: path}, Host: u.Host,
		Header: http.Header{},
	}
	for k, vs := range headers {
		switch strings.ToLower(k) {
		case "upgrade", "connection", "sec-websocket-key", "sec-websocket-version":
			continue
		}
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Sec-WebSocket-Key", key)
	req.Header.Set("Sec-WebSocket-Version", "13")

	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	if timeout > 0 {
		_ = conn.SetDeadline(time.Now().Add(timeout))
	}
	if err := req.Write(conn); err != nil {
		conn.Close()
		return nil, nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		conn.Close()
		if ctx.Err() != nil {
			return nil, nil, ctx.Err()
		}
		return nil, nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		conn.Close()
		msg := fmt.Sprintf("server did not upgrade the connection: HTTP %s", resp.Status)
		if s := strings.TrimSpace(string(snippet)); s != "" {
			msg += ": " + s
		}
		return nil, resp, errors.New(msg)
	}
	sum := sha1.Sum([]byte(key + wsGUID))
	if resp.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(sum[:]) {
		conn.Close()
		return nil, resp, errors.New("invalid Sec-WebSocket-Accept header from the server")
	}
	_ = conn.SetDeadline(time.Time{})
	return &wsConn{conn: conn, br: br, mask: true}, resp, nil
}

// message is one complete (reassembled) data message.
type message struct {
	binary bool
	data   []byte
}

// readMessage returns the next data message. Control frames are handled
// inside: pings are answered, a close frame returns io.EOF after echoing.
func (c *wsConn) readMessage() (message, error) {
	var buf []byte
	var first byte
	started := false
	for {
		fin, op, payload, err := c.readFrame()
		if err != nil {
			return message{}, err
		}
		switch op {
		case opPing:
			_ = c.writeFrame(opPong, payload)
			continue
		case opPong:
			continue
		case opClose:
			_ = c.writeFrame(opClose, payload)
			return message{}, io.EOF
		case opText, opBinary:
			if started {
				return message{}, errors.New("protocol error: new message started before the previous one finished")
			}
			started, first = true, op
		case opContinuation:
			if !started {
				return message{}, errors.New("protocol error: unexpected continuation frame")
			}
		default:
			return message{}, fmt.Errorf("protocol error: unknown opcode %d", op)
		}
		if len(buf)+len(payload) > maxMessageSize {
			return message{}, errors.New("message too large")
		}
		buf = append(buf, payload...)
		if fin {
			return message{binary: first == opBinary, data: buf}, nil
		}
	}
}

func (c *wsConn) readFrame() (fin bool, op byte, payload []byte, err error) {
	var h [2]byte
	if _, err = io.ReadFull(c.br, h[:]); err != nil {
		return
	}
	fin = h[0]&0x80 != 0
	op = h[0] & 0x0f
	masked := h[1]&0x80 != 0
	n := uint64(h[1] & 0x7f)
	switch n {
	case 126:
		var b [2]byte
		if _, err = io.ReadFull(c.br, b[:]); err != nil {
			return
		}
		n = uint64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err = io.ReadFull(c.br, b[:]); err != nil {
			return
		}
		n = binary.BigEndian.Uint64(b[:])
	}
	if n > maxMessageSize {
		err = errors.New("frame too large")
		return
	}
	var maskKey [4]byte
	if masked {
		if _, err = io.ReadFull(c.br, maskKey[:]); err != nil {
			return
		}
	}
	payload = make([]byte, n)
	if _, err = io.ReadFull(c.br, payload); err != nil {
		return
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return
}

func (c *wsConn) writeFrame(op byte, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	hdr := []byte{0x80 | op}
	maskBit := byte(0)
	if c.mask {
		maskBit = 0x80
	}
	switch n := len(payload); {
	case n < 126:
		hdr = append(hdr, maskBit|byte(n))
	case n <= 0xffff:
		hdr = append(hdr, maskBit|126, byte(n>>8), byte(n))
	default:
		var b [8]byte
		binary.BigEndian.PutUint64(b[:], uint64(n))
		hdr = append(hdr, maskBit|127)
		hdr = append(hdr, b[:]...)
	}
	body := payload
	if c.mask {
		var key [4]byte
		_, _ = rand.Read(key[:])
		hdr = append(hdr, key[:]...)
		body = make([]byte, len(payload))
		for i, b := range payload {
			body[i] = b ^ key[i%4]
		}
	}
	_ = c.conn.SetWriteDeadline(time.Now().Add(15 * time.Second))
	if _, err := c.conn.Write(append(hdr, body...)); err != nil {
		return err
	}
	return nil
}

func (c *wsConn) writeMessage(binaryMsg bool, data []byte) error {
	if binaryMsg {
		return c.writeFrame(opBinary, data)
	}
	return c.writeFrame(opText, data)
}

// close sends a close frame and closes the socket.
func (c *wsConn) close() {
	_ = c.writeFrame(opClose, []byte{0x03, 0xe8}) // 1000 normal closure
	_ = c.conn.Close()
}
