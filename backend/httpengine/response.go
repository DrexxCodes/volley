package httpengine

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"volley/backend/models"
)

var tlsVersions = map[uint16]string{
	tls.VersionTLS10: "TLS 1.0",
	tls.VersionTLS11: "TLS 1.1",
	tls.VersionTLS12: "TLS 1.2",
	tls.VersionTLS13: "TLS 1.3",
}

func fillResponse(resp *models.Response, hres *http.Response, data []byte) {
	resp.Status = hres.StatusCode
	resp.StatusText = strings.TrimSpace(strings.TrimPrefix(hres.Status, strconv.Itoa(hres.StatusCode)))
	resp.Proto = hres.Proto
	resp.ContentType = hres.Header.Get("Content-Type")
	if hres.Request != nil && hres.Request.URL != nil {
		resp.URL = hres.Request.URL.String()
	}
	keys := make([]string, 0, len(hres.Header))
	for k := range hres.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		for _, v := range hres.Header[k] {
			resp.Headers = append(resp.Headers, models.KeyValue{Key: k, Value: v, Enabled: true})
		}
	}
	host := ""
	if hres.Request != nil && hres.Request.URL != nil {
		host = hres.Request.URL.Hostname()
	}
	for _, c := range hres.Cookies() {
		resp.Cookies = append(resp.Cookies, convertCookie(c, host))
	}
	if isText(resp.ContentType, data) {
		resp.Body, resp.BodyEncoding = string(data), "text"
	} else {
		resp.Body, resp.BodyEncoding = base64.StdEncoding.EncodeToString(data), "base64"
	}
	if hres.TLS != nil {
		resp.TLS = tlsInfo(hres.TLS)
	}
}

func convertCookie(c *http.Cookie, host string) models.Cookie {
	out := models.Cookie{
		Name: c.Name, Value: c.Value, Domain: c.Domain, Path: c.Path,
		MaxAge: c.MaxAge, Secure: c.Secure, HTTPOnly: c.HttpOnly,
	}
	if out.Domain == "" {
		out.Domain = host
	}
	if out.Path == "" {
		out.Path = "/"
	}
	if !c.Expires.IsZero() {
		out.Expires = c.Expires.UTC().Format(time.RFC1123)
	}
	switch c.SameSite {
	case http.SameSiteLaxMode:
		out.SameSite = "Lax"
	case http.SameSiteStrictMode:
		out.SameSite = "Strict"
	case http.SameSiteNoneMode:
		out.SameSite = "None"
	}
	return out
}

func tlsInfo(cs *tls.ConnectionState) *models.TLSInfo {
	info := &models.TLSInfo{
		Version:     tlsVersions[cs.Version],
		CipherSuite: tls.CipherSuiteName(cs.CipherSuite),
		ServerName:  cs.ServerName,
		Protocol:    cs.NegotiatedProtocol,
		DNSNames:    []string{},
		ChainLength: len(cs.PeerCertificates),
	}
	if info.Version == "" {
		info.Version = fmt.Sprintf("0x%04x", cs.Version)
	}
	if len(cs.PeerCertificates) > 0 {
		c := cs.PeerCertificates[0]
		info.Subject = c.Subject.String()
		info.Issuer = c.Issuer.String()
		info.NotBefore = c.NotBefore.UTC().Format(time.RFC3339)
		info.NotAfter = c.NotAfter.UTC().Format(time.RFC3339)
		if c.DNSNames != nil {
			info.DNSNames = c.DNSNames
		}
	}
	return info
}

// isText decides whether a body can be shown as text or must be base64.
func isText(contentType string, data []byte) bool {
	if len(data) == 0 {
		return true
	}
	mt, _, _ := mime.ParseMediaType(contentType)
	mt = strings.ToLower(mt)
	if strings.HasPrefix(mt, "text/") || strings.Contains(mt, "json") || strings.Contains(mt, "xml") ||
		strings.Contains(mt, "javascript") || mt == "application/x-www-form-urlencoded" || mt == "application/graphql" {
		return true
	}
	chunk := data
	if len(chunk) > 8192 {
		chunk = chunk[:8192]
		for i := 0; i < utf8.UTFMax && !utf8.Valid(chunk); i++ {
			chunk = chunk[:len(chunk)-1]
		}
	}
	return bytes.IndexByte(chunk, 0) < 0 && utf8.Valid(chunk)
}

// classify turns a Go error into a readable message and a hint.
func classify(ctx context.Context, resp *models.Response, err error, o Options) {
	resp.Error = err.Error()
	var (
		dnsErr      *net.DNSError
		unknownAuth x509.UnknownAuthorityError
		hostErr     x509.HostnameError
		certInvalid x509.CertificateInvalidError
	)
	switch {
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded):
		resp.Error = fmt.Sprintf("Request timed out after %s", o.Timeout)
		resp.ErrorHint = "Raise the timeout in Settings or in this request's Settings tab."
	case errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled):
		resp.Cancelled = true
		resp.Error = "Request cancelled"
	case errors.As(err, &dnsErr):
		resp.ErrorHint = "The host name could not be resolved. Check the URL and your network connection."
	case errors.Is(err, syscall.ECONNREFUSED):
		resp.ErrorHint = "Connection refused. Nothing is listening on that host and port. Is the server running?"
	case errors.As(err, &unknownAuth), errors.As(err, &hostErr), errors.As(err, &certInvalid):
		resp.ErrorHint = "The server certificate is not trusted. For a dev server, turn off TLS verification in Settings or add its CA certificate."
	case strings.Contains(err.Error(), "tls:"):
		resp.ErrorHint = "The TLS handshake failed. The server may not speak HTTPS on this port."
	case strings.Contains(err.Error(), "malformed HTTP response"):
		resp.ErrorHint = "The server did not answer with HTTP. Check the port and the http:// or https:// scheme."
	}
}
