package netcheck

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"time"
)

const (
	stunBindingRequest  uint16 = 0x0001
	stunBindingResponse uint16 = 0x0101
	stunMagicCookie     uint32 = 0x2112A442
	stunAttrMappedAddr  uint16 = 0x0001
	stunAttrXorMapped   uint16 = 0x0020
)

func buildBindingRequest() ([]byte, [12]byte, error) {
	var txID [12]byte
	if _, err := rand.Read(txID[:]); err != nil {
		return nil, txID, err
	}
	pkt := make([]byte, 20)
	binary.BigEndian.PutUint16(pkt[0:2], stunBindingRequest)
	binary.BigEndian.PutUint16(pkt[2:4], 0)
	binary.BigEndian.PutUint32(pkt[4:8], stunMagicCookie)
	copy(pkt[8:20], txID[:])
	return pkt, txID, nil
}

func parseBindingResponse(b []byte, txID [12]byte) (string, error) {
	if len(b) < 20 {
		return "", errors.New("stun packet too short")
	}
	msgType := binary.BigEndian.Uint16(b[0:2])
	if msgType != stunBindingResponse {
		return "", fmt.Errorf("unexpected stun message type: 0x%04x", msgType)
	}
	msgLen := int(binary.BigEndian.Uint16(b[2:4]))
	if 20+msgLen > len(b) {
		return "", errors.New("stun length exceeds packet size")
	}
	cookie := binary.BigEndian.Uint32(b[4:8])
	if cookie != stunMagicCookie {
		return "", errors.New("invalid stun magic cookie")
	}
	for i := 0; i < 12; i++ {
		if b[8+i] != txID[i] {
			return "", errors.New("stun transaction id mismatch")
		}
	}

	attrs := b[20 : 20+msgLen]
	var fallbackMapped string
	off := 0
	for off+4 <= len(attrs) {
		attrType := binary.BigEndian.Uint16(attrs[off : off+2])
		attrLen := int(binary.BigEndian.Uint16(attrs[off+2 : off+4]))
		off += 4
		if off+attrLen > len(attrs) {
			break
		}
		val := attrs[off : off+attrLen]

		switch attrType {
		case stunAttrXorMapped:
			if len(val) >= 8 && val[1] == 0x01 {
				port := binary.BigEndian.Uint16(val[2:4]) ^ uint16(stunMagicCookie>>16)
				ipRaw := binary.BigEndian.Uint32(val[4:8]) ^ stunMagicCookie
				ip := net.IPv4(byte(ipRaw>>24), byte(ipRaw>>16), byte(ipRaw>>8), byte(ipRaw))
				return fmt.Sprintf("%s:%d", ip.String(), port), nil
			}
		case stunAttrMappedAddr:
			if fallbackMapped == "" && len(val) >= 8 && val[1] == 0x01 {
				port := binary.BigEndian.Uint16(val[2:4])
				ip := net.IPv4(val[4], val[5], val[6], val[7])
				fallbackMapped = fmt.Sprintf("%s:%d", ip.String(), port)
			}
		}

		// Attributes are padded to 4-byte boundaries.
		padded := (attrLen + 3) &^ 3
		off += padded
	}

	return fallbackMapped, nil
}

// CheckSTUN sends real RFC 5389 UDP STUN Binding Requests to test Discord Voice / UDP reachability.
func CheckSTUN(ctx context.Context, servers []string) ServiceResult {
	res := ServiceResult{
		ID:   "discord_voice",
		Name: "Discord Voice (UDP)",
	}
	if len(servers) == 0 {
		res.Error = "no STUN servers configured"
		return res
	}

	deadline := time.Now().Add(CheckTimeout)
	probeCtx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()

	var firstErr string
	for _, srv := range servers {
		if probeCtx.Err() != nil {
			if firstErr == "" {
				firstErr = probeCtx.Err().Error()
			}
			break
		}
		ep := probeSingleSTUN(probeCtx, srv, deadline)
		res.Endpoints = append(res.Endpoints, ep)
		if ep.OK {
			res.OK = true
			res.RTTMs = ep.RTTMs
			res.LatencyMs = ep.LatencyMs
			res.Error = ""
			return res
		}
		if firstErr == "" {
			firstErr = ep.Error
		}
	}

	res.Error = firstErr
	return res
}

func probeSingleSTUN(ctx context.Context, server string, overallDeadline time.Time) EndpointResult {
	ep := EndpointResult{URL: server}

	dialer := net.Dialer{Timeout: CheckTimeout}
	rawConn, err := dialer.DialContext(ctx, "udp4", server)
	if err != nil {
		ep.Error = err.Error()
		return ep
	}
	defer rawConn.Close()

	udpConn, ok := rawConn.(*net.UDPConn)
	if !ok {
		ep.Error = "unexpected connection type"
		return ep
	}

	req, txID, err := buildBindingRequest()
	if err != nil {
		ep.Error = err.Error()
		return ep
	}

	retransmitAt := []time.Duration{0, 500 * time.Millisecond, 1000 * time.Millisecond}
	buf := make([]byte, 1500)

	for i := range retransmitAt {
		if i > 0 {
			wait := retransmitAt[i] - retransmitAt[i-1]
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				ep.Error = ctx.Err().Error()
				return ep
			case <-timer.C:
			}
		}

		sendTime := time.Now()
		if !sendTime.Before(overallDeadline) {
			ep.Error = context.DeadlineExceeded.Error()
			return ep
		}

		if _, err := udpConn.Write(req); err != nil {
			ep.Error = err.Error()
			return ep
		}

		readEnd := sendTime.Add(500 * time.Millisecond)
		if i == len(retransmitAt)-1 || readEnd.After(overallDeadline) {
			readEnd = overallDeadline
		}
		_ = udpConn.SetReadDeadline(readEnd)

		for {
			n, err := udpConn.Read(buf)
			if err != nil {
				var ne net.Error
				if errors.As(err, &ne) && ne.Timeout() {
					break
				}
				ep.Error = err.Error()
				return ep
			}
			if _, parseErr := parseBindingResponse(buf[:n], txID); parseErr == nil {
				ep.OK = true
				rtt := round1(float64(time.Since(sendTime).Microseconds()) / 1000.0)
				ep.RTTMs = rtt
				ep.LatencyMs = rtt
				return ep
			}
		}
	}

	ep.Error = "stun timeout"
	return ep
}
