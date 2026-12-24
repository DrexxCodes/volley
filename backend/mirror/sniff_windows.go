package mirror

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"
)

// Capture on Windows goes through Npcap's wpcap.dll, loaded at run time so
// Volley still builds and starts without it.

type pcapHdr struct {
	sec, usec   int32
	caplen, len uint32
}

type bpfProgram struct {
	n     uint32
	insns uintptr
}

type npcap struct {
	handle, nextEx, closeFn uintptr
	skip                    int // link layer header length
}

func openSniffer(port int) (sniffer, error) {
	missing := errors.New("watching a port needs Npcap: install it from https://npcap.com, then start the mirror again")
	path, err := syscall.UTF16PtrFromString(filepath.Join(os.Getenv("SystemRoot"), "System32", "Npcap", "wpcap.dll"))
	if err != nil {
		return nil, missing
	}
	const alteredSearchPath = 0x8 // so Packet.dll is found next to wpcap.dll
	lib, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("LoadLibraryExW").Call(uintptr(unsafe.Pointer(path)), 0, alteredSearchPath)
	if lib == 0 {
		return nil, missing
	}
	fn := map[string]uintptr{}
	for _, name := range []string{"pcap_open_live", "pcap_next_ex", "pcap_close", "pcap_datalink", "pcap_compile", "pcap_setfilter"} {
		if fn[name], err = syscall.GetProcAddress(syscall.Handle(lib), name); err != nil {
			return nil, missing
		}
	}
	device, _ := syscall.BytePtrFromString(`\Device\NPF_Loopback`)
	var errbuf [256]byte
	h, _, _ := syscall.SyscallN(fn["pcap_open_live"], uintptr(unsafe.Pointer(device)), 1<<18, 0, 100, uintptr(unsafe.Pointer(&errbuf[0])))
	if h == 0 {
		return nil, errors.New("Npcap could not open the loopback adapter (reinstall Npcap with loopback support, or run Volley as administrator): " + string(bytes.TrimRight(errbuf[:], "\x00")))
	}
	n := &npcap{handle: h, nextEx: fn["pcap_next_ex"], closeFn: fn["pcap_close"]}
	link, _, _ := syscall.SyscallN(fn["pcap_datalink"], h)
	switch int32(link) {
	case 0: // DLT_NULL
		n.skip = 4
	case 1: // Ethernet
		n.skip = 14
	}
	expr, _ := syscall.BytePtrFromString("tcp port " + strconv.Itoa(port))
	var prog bpfProgram
	if r, _, _ := syscall.SyscallN(fn["pcap_compile"], h, uintptr(unsafe.Pointer(&prog)), uintptr(unsafe.Pointer(expr)), 1, 0xffffffff); int32(r) == 0 {
		syscall.SyscallN(fn["pcap_setfilter"], h, uintptr(unsafe.Pointer(&prog))) // only an optimisation
	}
	return n, nil
}

func (n *npcap) next() ([]byte, error) {
	var hdr *pcapHdr
	var data *byte
	r, _, _ := syscall.SyscallN(n.nextEx, n.handle, uintptr(unsafe.Pointer(&hdr)), uintptr(unsafe.Pointer(&data)))
	switch int32(r) {
	case 1:
		if int(hdr.caplen) <= n.skip {
			return nil, nil
		}
		return append([]byte(nil), unsafe.Slice(data, hdr.caplen)[n.skip:]...), nil
	case 0:
		return nil, nil
	}
	return nil, errors.New("Npcap read failed")
}

func (n *npcap) close() { syscall.SyscallN(n.closeFn, n.handle) }
