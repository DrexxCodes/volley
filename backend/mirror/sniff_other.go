//go:build !windows && !linux

package mirror

import "errors"

func openSniffer(int) (sniffer, error) {
	return nil, errors.New("watching a port is not supported on this system yet; use forward mode")
}
