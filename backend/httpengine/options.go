// Package httpengine sends HTTP requests with Go's net/http and reports a
// detailed latency breakdown (DNS, TCP, TLS, send, wait, download).
package httpengine

import (
	"net/http"
	"time"

	"volley/backend/models"
)

// Options configures an Engine.
type Options struct {
	Timeout         time.Duration // 0 means no timeout
	FollowRedirects bool
	MaxRedirects    int
	VerifyTLS       bool
	ProxyMode       string // none, system or custom
	ProxyURL        string
	CACertPath      string
	ClientCertPath  string
	ClientKeyPath   string
	MaxBodyBytes    int64
	Jar             http.CookieJar
	DiscardBody     bool // count bytes but do not keep the body (load tests)
	UserAgent       string
}

// OptionsFromSettings merges global settings with per-request overrides.
// jar is only used when the cookie jar is enabled in settings.
func OptionsFromSettings(s models.Settings, rs models.RequestSettings, jar http.CookieJar) Options {
	o := Options{
		Timeout:         time.Duration(s.TimeoutMs) * time.Millisecond,
		FollowRedirects: s.FollowRedirects,
		MaxRedirects:    s.MaxRedirects,
		VerifyTLS:       s.VerifyTLS,
		ProxyMode:       s.Proxy.Mode,
		ProxyURL:        s.Proxy.URL,
		CACertPath:      s.CACertPath,
		ClientCertPath:  s.ClientCertPath,
		ClientKeyPath:   s.ClientKeyPath,
		MaxBodyBytes:    int64(s.MaxResponseMB) << 20,
		UserAgent:       s.UserAgent,
	}
	if s.UseCookieJar && jar != nil {
		o.Jar = jar
	}
	if rs.TimeoutMs != nil {
		o.Timeout = time.Duration(*rs.TimeoutMs) * time.Millisecond
	}
	if rs.FollowRedirects != nil {
		o.FollowRedirects = *rs.FollowRedirects
	}
	if rs.MaxRedirects != nil {
		o.MaxRedirects = *rs.MaxRedirects
	}
	if rs.VerifyTLS != nil {
		o.VerifyTLS = *rs.VerifyTLS
	}
	return o
}
