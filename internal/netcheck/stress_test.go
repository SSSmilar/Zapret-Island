package netcheck

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"zapret-island/internal/config"
)

func TestStressTester_InitialStatusSerializesEmptyArray(t *testing.T) {
	tester := &StressTester{}
	raw, err := json.Marshal(tester.Status())
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	s := string(raw)
	if !strings.Contains(s, `"servers":[]`) || strings.Contains(s, `"servers":null`) {
		t.Fatalf("expected non-null empty servers array in JSON, got %s", s)
	}
}

func TestComputeStressVerdict(t *testing.T) {
	cases := []struct {
		name     string
		sent     int
		lost     int
		spikes   int
		lossPct  float64
		jitterMs float64
		wantCode string
		wantLbl  string
	}{
		{name: "idle", sent: 0, wantCode: "", wantLbl: ""},
		{name: "clean", sent: 240, lost: 0, spikes: 2, lossPct: 0, jitterMs: 4.5, wantCode: "clean", wantLbl: "Чисто"},
		{name: "spikes_count", sent: 240, lost: 0, spikes: 3, lossPct: 0, jitterMs: 5.0, wantCode: "spikes", wantLbl: "Спайки"},
		{name: "spikes_jitter", sent: 240, lost: 0, spikes: 0, lossPct: 0, jitterMs: 15.1, wantCode: "spikes", wantLbl: "Спайки"},
		{name: "spikes_tiny_loss", sent: 240, lost: 1, spikes: 0, lossPct: 0.4, jitterMs: 2.0, wantCode: "spikes", wantLbl: "Спайки"},
		{name: "loss_threshold", sent: 240, lost: 3, spikes: 0, lossPct: 1.0, jitterMs: 2.0, wantCode: "loss", wantLbl: "Потери"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, lbl := ComputeStressVerdict(tc.sent, tc.lost, tc.spikes, tc.lossPct, tc.jitterMs)
			if code != tc.wantCode || lbl != tc.wantLbl {
				t.Fatalf("got (%q, %q), want (%q, %q)", code, lbl, tc.wantCode, tc.wantLbl)
			}
		})
	}
}

func TestStressServerState_MetricsOrderHistoryAndSpikes(t *testing.T) {
	srv := config.ValorantServer{ID: "stockholm", Name: "Stockholm", Region: "SE", Host: "185.76.9.135"}
	st := newStressServerState(srv, 70)

	// Record out-of-order: seq 1 completes before seq 0 (lost timeout).
	st.record(1, true, 30.0)
	if snap := st.snapshot(true); snap.Sent != 0 {
		t.Fatalf("expected commit barrier to hold seq 1 until seq 0 arrives, got sent=%d", snap.Sent)
	}

	st.record(0, false, -1)
	snap := st.snapshot(true)
	if snap.Sent != 2 || snap.Lost != 1 {
		t.Fatalf("after seq 0: sent=%d lost=%d, want 2/1", snap.Sent, snap.Lost)
	}
	if len(snap.History) != 2 || snap.History[0] != -1 || snap.History[1] != 30.0 {
		t.Fatalf("unexpected history order: %v", snap.History)
	}

	// Fill up to 65 packets to verify 60-element sliding window + spike counting.
	for seq := 2; seq < 65; seq++ {
		ms := 30.0
		if seq == 10 {
			ms = 55.0 // > avg (~30) + 20 -> spike
		}
		if seq == 20 {
			ms = 125.0 // > 120ms -> spike
		}
		st.record(seq, true, ms)
	}

	final := st.snapshot(false)
	if final.Sent != 65 || final.Lost != 1 {
		t.Fatalf("final sent/lost = %d/%d, want 65/1", final.Sent, final.Lost)
	}
	if len(final.History) != stressHistoryLimit {
		t.Fatalf("history len = %d, want %d", len(final.History), stressHistoryLimit)
	}
	if final.Spikes != 2 {
		t.Fatalf("spikes = %d, want 2", final.Spikes)
	}
	if math.Abs(final.LossPct-1.5) > 0.05 {
		t.Fatalf("lossPct = %v, want 1.5", final.LossPct)
	}
	if final.VerdictCode != "loss" || final.Verdict != "Потери" {
		t.Fatalf("verdict = (%q, %q), want (loss, Потери)", final.VerdictCode, final.Verdict)
	}
}

func TestStressTester_LoopbackAndStop(t *testing.T) {
	h, err := icmpOpen()
	if err != nil {
		t.Skipf("ICMP handle unavailable in this environment: %v", err)
	}
	icmpClose(h)

	var mu sync.Mutex
	var ticks []StressSnapshot
	doneCh := make(chan StressSnapshot, 1)

	tester := &StressTester{
		Cfg: func() config.Config {
			return config.Config{
				ValorantServers: []config.ValorantServer{
					{ID: "loopback", Name: "Loopback", Region: "LO", Host: "127.0.0.1"},
				},
			}
		},
		StrategyInfo: func() (string, bool) {
			return "general (ALT9)", true
		},
		OnTick: func(snap StressSnapshot) {
			mu.Lock()
			ticks = append(ticks, snap)
			mu.Unlock()
			if !snap.Running {
				select {
				case doneCh <- snap:
				default:
				}
			}
		},
		ProbeInterval: 50 * time.Millisecond,
		EmitInterval:  100 * time.Millisecond,
		PacketTimeout: 250 * time.Millisecond,
	}

	if err := tester.Start(context.Background(), 1); err != nil {
		t.Fatalf("Start: %v", err)
	}

	select {
	case final := <-doneCh:
		if final.Running {
			t.Fatalf("final snapshot should have running=false")
		}
		if final.StrategyLabel != "general (ALT9)" || !final.ZapretActive {
			t.Fatalf("unexpected strategy info: %q active=%v", final.StrategyLabel, final.ZapretActive)
		}
		if len(final.Servers) != 1 || final.Servers[0].Sent == 0 {
			t.Fatalf("expected loopback packets sent, got %+v", final.Servers)
		}
		if final.Servers[0].VerdictCode == "" {
			t.Fatalf("expected non-empty final verdict")
		}
	case <-time.After(4 * time.Second):
		tester.Stop()
		t.Fatalf("timed out waiting for stress test completion")
	}

	// Also verify early Stop() cancels promptly on a longer run.
	doneCancel := make(chan StressSnapshot, 1)
	tester.OnTick = func(snap StressSnapshot) {
		if !snap.Running {
			select {
			case doneCancel <- snap:
			default:
			}
		}
	}
	if err := tester.Start(context.Background(), 60); err != nil {
		t.Fatalf("Start second run: %v", err)
	}
	time.Sleep(150 * time.Millisecond)
	tester.Stop()

	select {
	case stopped := <-doneCancel:
		if stopped.Running {
			t.Fatalf("stopped snapshot should have running=false")
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("Stop() did not finish promptly")
	}
}
