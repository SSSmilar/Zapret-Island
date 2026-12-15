package netcheck

import (
	"context"
	"encoding/binary"
	"net"
	"testing"
)

func TestSTUNPacketBuildAndParse(t *testing.T) {
	req, txID, err := buildBindingRequest()
	if err != nil {
		t.Fatalf("buildBindingRequest: %v", err)
	}
	if len(req) != 20 {
		t.Fatalf("expected 20-byte request, got %d", len(req))
	}
	if gotType := binary.BigEndian.Uint16(req[0:2]); gotType != stunBindingRequest {
		t.Fatalf("unexpected type: 0x%04x", gotType)
	}
	if gotCookie := binary.BigEndian.Uint32(req[4:8]); gotCookie != stunMagicCookie {
		t.Fatalf("unexpected cookie: 0x%08x", gotCookie)
	}

	// Craft a valid Binding Success Response with XOR-MAPPED-ADDRESS 203.0.113.5:54321
	resp := make([]byte, 20+12)
	binary.BigEndian.PutUint16(resp[0:2], stunBindingResponse)
	binary.BigEndian.PutUint16(resp[2:4], 12)
	binary.BigEndian.PutUint32(resp[4:8], stunMagicCookie)
	copy(resp[8:20], txID[:])

	binary.BigEndian.PutUint16(resp[20:22], stunAttrXorMapped)
	binary.BigEndian.PutUint16(resp[22:24], 8)
	resp[24] = 0
	resp[25] = 0x01 // IPv4
	xorPort := uint16(54321) ^ uint16(stunMagicCookie>>16)
	binary.BigEndian.PutUint16(resp[26:28], xorPort)
	rawIP := binary.BigEndian.Uint32([]byte{203, 0, 113, 5}) ^ stunMagicCookie
	binary.BigEndian.PutUint32(resp[28:32], rawIP)

	mapped, err := parseBindingResponse(resp, txID)
	if err != nil {
		t.Fatalf("parseBindingResponse: %v", err)
	}
	if mapped != "203.0.113.5:54321" {
		t.Fatalf("mapped = %q, want 203.0.113.5:54321", mapped)
	}

	// Mutated txID must fail validation.
	badTx := txID
	badTx[0] ^= 0xFF
	if _, err := parseBindingResponse(resp, badTx); err == nil {
		t.Fatalf("expected error on mismatched transaction ID")
	}
}

func TestCheckSTUN_LocalUDPServer(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("ListenPacket: %v", err)
	}
	defer pc.Close()

	go func() {
		buf := make([]byte, 512)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			if n < 20 {
				continue
			}
			resp := make([]byte, 20)
			binary.BigEndian.PutUint16(resp[0:2], stunBindingResponse)
			binary.BigEndian.PutUint16(resp[2:4], 0)
			binary.BigEndian.PutUint32(resp[4:8], stunMagicCookie)
			copy(resp[8:20], buf[8:20])
			_, _ = pc.WriteTo(resp, addr)
		}
	}()

	res := CheckSTUN(context.Background(), []string{pc.LocalAddr().String()})
	if !res.OK {
		t.Fatalf("expected CheckSTUN OK, got error: %s", res.Error)
	}
	if len(res.Endpoints) != 1 || !res.Endpoints[0].OK {
		t.Fatalf("unexpected endpoints: %+v", res.Endpoints)
	}
}
