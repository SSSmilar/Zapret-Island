//go:build windows

package netcheck

import (
	"encoding/binary"
	"fmt"
	"net"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iphlpapi            = windows.NewLazySystemDLL("iphlpapi.dll")
	procIcmpCreateFile  = iphlpapi.NewProc("IcmpCreateFile")
	procIcmpCloseHandle = iphlpapi.NewProc("IcmpCloseHandle")
	procIcmpSendEcho    = iphlpapi.NewProc("IcmpSendEcho")
	procGetIfTable2     = iphlpapi.NewProc("GetIfTable2")
	procFreeMibTable    = iphlpapi.NewProc("FreeMibTable")
)

type ipOptionInformation struct {
	Ttl         uint8
	Tos         uint8
	Flags       uint8
	OptionsSize uint8
	OptionsData uintptr
}

// icmpEchoReply mirrors ICMP_ECHO_REPLY on 64-bit Windows (ipexport.h / icmpapi.h).
type icmpEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       ipOptionInformation
}

const ipSuccess = 0

func icmpOpen() (uintptr, error) {
	h, _, err := procIcmpCreateFile.Call()
	if h == 0 || h == uintptr(windows.InvalidHandle) {
		return 0, fmt.Errorf("IcmpCreateFile: %v", err)
	}
	return h, nil
}

func icmpClose(h uintptr) {
	if h != 0 && h != uintptr(windows.InvalidHandle) {
		procIcmpCloseHandle.Call(h)
	}
}

func icmpEcho(handle uintptr, ip net.IP, timeout time.Duration) (time.Duration, bool, error) {
	ip4 := ip.To4()
	if ip4 == nil {
		return 0, false, fmt.Errorf("not an IPv4 address: %v", ip)
	}

	destAddr := binary.LittleEndian.Uint32(ip4)
	payload := [32]byte{'z', 'a', 'p', 'r', 'e', 't', '-', 'i', 's', 'l', 'a', 'n', 'd'}

	replySize := unsafe.Sizeof(icmpEchoReply{}) + uintptr(len(payload)) + 8 + 16
	replyBuf := make([]byte, replySize)

	timeoutMs := uint32(timeout.Milliseconds())
	if timeoutMs == 0 {
		timeoutMs = 1000
	}

	start := time.Now()
	ret, _, callErr := procIcmpSendEcho.Call(
		handle,
		uintptr(destAddr),
		uintptr(unsafe.Pointer(&payload[0])),
		uintptr(len(payload)),
		0,
		uintptr(unsafe.Pointer(&replyBuf[0])),
		replySize,
		uintptr(timeoutMs),
	)
	elapsed := time.Since(start)

	if ret == 0 {
		return 0, false, callErr
	}

	reply := (*icmpEchoReply)(unsafe.Pointer(&replyBuf[0]))
	if reply.Status != ipSuccess {
		return 0, false, fmt.Errorf("icmp status %d", reply.Status)
	}
	return elapsed, true, nil
}
