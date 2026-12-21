package httpengine

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// isLocalhostSubdomain reports whether host is a name under ".localhost".
func isLocalhostSubdomain(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	return strings.HasSuffix(host, ".localhost")
}

// DialContext dials like d, but sends *.localhost names to the loopback
// interface, as browsers do (RFC 6761). The Windows resolver does not.
// Only the connection target changes: the Host header and TLS server name
// still carry the original name, so subdomain routing keeps working.
func DialContext(d *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if host, port, err := net.SplitHostPort(addr); err == nil && isLocalhostSubdomain(host) {
			addr = net.JoinHostPort("localhost", port)
		}
		return d.DialContext(ctx, network, addr)
	}
}

// bypassLocalhost keeps *.localhost requests off an environment proxy.
func bypassLocalhost(next func(*http.Request) (*url.URL, error)) func(*http.Request) (*url.URL, error) {
	return func(r *http.Request) (*url.URL, error) {
		if isLocalhostSubdomain(r.URL.Hostname()) {
			return nil, nil
		}
		return next(r)
	}
}
