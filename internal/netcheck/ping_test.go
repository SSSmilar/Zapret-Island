package netcheck

import (
	"context"
	"math"
	"net"
	"strconv"
	"testing"
)

func TestComputeStats(t *testing.T) {
	loss, avg, minVal, maxVal, jitter := computeStats([]float64{10, 12, 11, 15}, 10)
	if loss != 60.0 {
		t.Fatalf("loss = %v, want 60", loss)
	}
	if avg != 12.0 {
		t.Fatalf("avg = %v, want 12", avg)
	}
	if minVal != 10.0 || maxVal != 15.0 {
		t.Fatalf("min/max = %v/%v, want 10/15", minVal, maxVal)
	}
	// |12-10| + |11-12| + |15-11| = 2 + 1 + 4 = 7 / 3 = 2.333... -> 2.3
	if math.Abs(jitter-2.3) > 0.05 {
		t.Fatalf("jitter = %v, want ~2.3", jitter)
	}
}

func TestRunTCPSeries_LocalListener(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	_, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	rtts, err := runTCPSeries(context.Background(), "127.0.0.1", port, 3)
	if err != nil {
		t.Fatalf("runTCPSeries error: %v", err)
	}
	if len(rtts) != 3 {
		t.Fatalf("got %d samples, want 3", len(rtts))
	}
}

func TestPingSeries_LoopbackICMP(t *testing.T) {
	h, err := icmpOpen()
	if err != nil {
		t.Skipf("ICMP handle unavailable in this environment: %v", err)
	}
	icmpClose(h)

	stats := PingSeries(context.Background(), "127.0.0.1", 2, 0)
	if stats.Method != "icmp" || stats.Received == 0 {
		t.Fatalf("expected loopback ICMP reply, got %+v", stats)
	}
}
