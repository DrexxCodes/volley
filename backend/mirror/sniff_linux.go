package mirror

import (
	"errors"
	"net"
	"syscall"
)

type packetSocket struct {
	fd  int
	buf []byte
}

func openSniffer(int) (sniffer, error) {
	const allProtocols = 0x0300 // ETH_P_ALL in network byte order
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_DGRAM, allProtocols)
	if err != nil {
		return nil, errors.New("watching a port needs packet capture rights: run `sudo setcap cap_net_raw+ep` on the Volley binary")
	}
	lo, err := net.InterfaceByName("lo")
	if err == nil {
		err = syscall.Bind(fd, &syscall.SockaddrLinklayer{Protocol: allProtocols, Ifindex: lo.Index})
	}
	if err == nil {
		err = syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &syscall.Timeval{Usec: 100000})
	}
	if err != nil {
		syscall.Close(fd)
		return nil, err
	}
	_ = syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, syscall.SO_RCVBUF, 8<<20)
	return &packetSocket{fd: fd, buf: make([]byte, 1<<17)}, nil
}

func (s *packetSocket) next() ([]byte, error) {
	n, _, err := syscall.Recvfrom(s.fd, s.buf, 0)
	if err == syscall.EAGAIN || err == syscall.EINTR {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.buf[:n], nil
}

func (s *packetSocket) close() { syscall.Close(s.fd) }
