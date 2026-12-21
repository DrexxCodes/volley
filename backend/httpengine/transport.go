package httpengine

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"
)

// TLSConfig builds the client TLS configuration from the options.
func TLSConfig(o Options) (*tls.Config, error) {
	cfg := &tls.Config{InsecureSkipVerify: !o.VerifyTLS} //nolint:gosec // user controlled setting
	if o.CACertPath != "" {
		pem, err := os.ReadFile(o.CACertPath)
		if err != nil {
			return nil, fmt.Errorf("cannot read CA certificate: %w", err)
		}
		pool, _ := x509.SystemCertPool()
		if pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("no valid certificates found in the CA certificate file")
		}
		cfg.RootCAs = pool
	}
	if o.ClientCertPath != "" {
		cert, err := tls.LoadX509KeyPair(o.ClientCertPath, o.ClientKeyPath)
		if err != nil {
			return nil, fmt.Errorf("cannot load client certificate: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}
	return cfg, nil
}

// ProxyFunc returns the proxy selector for the options (nil means direct).
func ProxyFunc(o Options) (func(*http.Request) (*url.URL, error), error) {
	switch o.ProxyMode {
	case "none":
		return nil, nil
	case "custom":
		if o.ProxyURL == "" {
			return nil, nil
		}
		u, err := url.Parse(o.ProxyURL)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("invalid proxy URL %q", o.ProxyURL)
		}
		return http.ProxyURL(u), nil
	default:
		return bypassLocalhost(http.ProxyFromEnvironment), nil
	}
}

// NewTransport builds an http.Transport for the options.
func NewTransport(o Options) (*http.Transport, error) {
	tlsCfg, err := TLSConfig(o)
	if err != nil {
		return nil, err
	}
	proxy, err := ProxyFunc(o)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}
	return &http.Transport{
		Proxy:                 proxy,
		DialContext:           DialContext(dialer),
		TLSClientConfig:       tlsCfg,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   256,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: time.Second,
	}, nil
}
