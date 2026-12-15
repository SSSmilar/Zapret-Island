package netcheck

import (
	"path/filepath"
	"testing"
	"time"
)

func TestResultsStore_RoundTripAndHistoryCap(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.json")
	store := NewResultsStore(path)

	for i := 0; i < 25; i++ {
		rep := Report{
			Timestamp:     int64(1000 + i),
			TimestampText: "14.12.2026 22:00",
			Strategy:      "general.bat",
			Score:         i % 5,
			MaxScore:      4,
			AvgPingMs:     float64(30 + i),
		}
		if err := store.Put("general.bat", "general", rep); err != nil {
			t.Fatalf("Put(%d): %v", i, err)
		}
	}
	if err := store.SetBenchmarkDone("general.bat", time.Unix(2000, 0)); err != nil {
		t.Fatalf("SetBenchmarkDone: %v", err)
	}

	reloaded := NewResultsStore(path)
	data, err := reloaded.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if data.BestStrategy != "general.bat" {
		t.Fatalf("BestStrategy = %q, want general.bat", data.BestStrategy)
	}
	sr, ok := data.Strategies["general.bat"]
	if !ok {
		t.Fatalf("missing strategy general.bat")
	}
	if len(sr.History) != maxHistoryEntries {
		t.Fatalf("history len = %d, want %d", len(sr.History), maxHistoryEntries)
	}
	if sr.History[0].Timestamp != 1005 || sr.History[len(sr.History)-1].Timestamp != 1024 {
		t.Fatalf("unexpected history bounds: first=%+v last=%+v", sr.History[0], sr.History[len(sr.History)-1])
	}
}
