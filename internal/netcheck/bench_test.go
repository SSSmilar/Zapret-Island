package netcheck

import (
	"context"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
)

type fakeController struct {
	mu      sync.Mutex
	running bool
	active  string
	calls   []string
}

func (f *fakeController) Start(fileName string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = true
	f.active = fileName
	f.calls = append(f.calls, "start:"+fileName)
	return nil
}

func (f *fakeController) Stop() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = false
	f.active = ""
	f.calls = append(f.calls, "stop")
	return nil
}

func (f *fakeController) ActiveFileName() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active
}

func (f *fakeController) IsRunning() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.running
}

func TestBenchmark_CompleteAndRestore(t *testing.T) {
	ctrl := &fakeController{running: true, active: "orig.bat"}
	store := NewResultsStore(filepath.Join(t.TempDir(), "results.json"))

	doneCh := make(chan BenchSummary, 1)
	b := &Benchmark{
		Ctrl:      ctrl,
		Store:     store,
		StopDelay: time.Millisecond,
		InitDelay: time.Millisecond,
		Check: func(ctx context.Context, strategy string) Report {
			score := 3
			ping := 42.0
			if strategy == "b.bat" {
				score = 4
				ping = 35.0
			}
			return Report{
				Timestamp:     100,
				TimestampText: "14.12.2026 22:00",
				Strategy:      strategy,
				Score:         score,
				MaxScore:      4,
				AvgPingMs:     ping,
			}
		},
		OnDone: func(s BenchSummary) {
			doneCh <- s
		},
	}

	if err := b.Start(context.Background(), []string{"a.bat", "b.bat"}); err != nil {
		t.Fatalf("Start: %v", err)
	}

	summary := <-doneCh
	if summary.Cancelled {
		t.Fatalf("expected non-cancelled benchmark")
	}
	if summary.Best != "b.bat" {
		t.Fatalf("Best = %q, want b.bat", summary.Best)
	}
	if summary.Completed != 2 {
		t.Fatalf("Completed = %d, want 2", summary.Completed)
	}

	wantCalls := []string{"stop", "start:a.bat", "stop", "start:b.bat", "stop", "start:orig.bat"}
	if !reflect.DeepEqual(ctrl.calls, wantCalls) {
		t.Fatalf("calls = %v, want %v", ctrl.calls, wantCalls)
	}
	if !ctrl.IsRunning() || ctrl.ActiveFileName() != "orig.bat" {
		t.Fatalf("expected original strategy restored, got running=%v active=%q", ctrl.IsRunning(), ctrl.ActiveFileName())
	}

	saved := store.Get()
	if saved.BestStrategy != "b.bat" || len(saved.Strategies) != 2 {
		t.Fatalf("unexpected saved results: %+v", saved)
	}
}

func TestBenchmark_CancelRestoresOriginal(t *testing.T) {
	ctrl := &fakeController{running: true, active: "orig.bat"}
	doneCh := make(chan BenchSummary, 1)

	var b *Benchmark
	b = &Benchmark{
		Ctrl:      ctrl,
		StopDelay: time.Millisecond,
		InitDelay: time.Millisecond,
		Check: func(ctx context.Context, strategy string) Report {
			if strategy == "a.bat" {
				b.Cancel()
			}
			return Report{Strategy: strategy, Score: 4, MaxScore: 4}
		},
		OnDone: func(s BenchSummary) {
			doneCh <- s
		},
	}

	if err := b.Start(context.Background(), []string{"a.bat", "b.bat"}); err != nil {
		t.Fatalf("Start: %v", err)
	}

	summary := <-doneCh
	if !summary.Cancelled {
		t.Fatalf("expected Cancelled=true")
	}
	if summary.Completed != 0 {
		t.Fatalf("expected Completed=0 when cancelled mid-check, got %d", summary.Completed)
	}
	if !ctrl.IsRunning() || ctrl.ActiveFileName() != "orig.bat" {
		t.Fatalf("expected original strategy restored after cancel")
	}
}

func TestBenchmark_KeepBestLeavesWinnerActive(t *testing.T) {
	ctrl := &fakeController{running: false}
	store := NewResultsStore(filepath.Join(t.TempDir(), "results.json"))

	doneCh := make(chan BenchSummary, 1)
	picked := ""
	b := &Benchmark{
		Ctrl:      ctrl,
		Store:     store,
		StopDelay: time.Millisecond,
		InitDelay: time.Millisecond,
		Check: func(ctx context.Context, strategy string) Report {
			score := 12
			ping := 60.0
			if strategy == "best.bat" {
				score = 15
				ping = 28.0
			}
			return Report{
				Timestamp:     200,
				TimestampText: "15.12.2026 12:00",
				Strategy:      strategy,
				Score:         score,
				MaxScore:      15,
				AvgPingMs:     ping,
			}
		},
		OnDone: func(s BenchSummary) {
			doneCh <- s
		},
	}

	if err := b.StartKeepBest(context.Background(), []string{"slow.bat", "best.bat"}, func(bestFile string) {
		picked = bestFile
	}); err != nil {
		t.Fatalf("StartKeepBest: %v", err)
	}

	summary := <-doneCh
	if summary.Cancelled {
		t.Fatalf("expected non-cancelled benchmark")
	}
	if summary.Best != "best.bat" || picked != "best.bat" {
		t.Fatalf("Best=%q picked=%q, want best.bat", summary.Best, picked)
	}
	if !ctrl.IsRunning() || ctrl.ActiveFileName() != "best.bat" {
		t.Fatalf("expected best.bat left active, got running=%v active=%q", ctrl.IsRunning(), ctrl.ActiveFileName())
	}
}
