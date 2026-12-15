package netcheck

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const maxHistoryEntries = 20

// HistoryEntry records a compact summary of a past strategy check.
type HistoryEntry struct {
	Timestamp int64   `json:"timestamp"`
	Score     int     `json:"score"`
	MaxScore  int     `json:"max_score"`
	AvgPingMs float64 `json:"avg_ping_ms"`
}

// StrategyResult stores the latest report and historical check runs for a .bat file.
type StrategyResult struct {
	FileName    string         `json:"file_name"`
	Name        string         `json:"name"`
	LastRun     int64          `json:"last_run"`
	LastRunText string         `json:"last_run_text"`
	Report      Report         `json:"report"`
	History     []HistoryEntry `json:"history"`
}

// ResultsFile is the persistent schema written to results.json.
type ResultsFile struct {
	UpdatedAt         int64                     `json:"updated_at"`
	LastBenchmark     int64                     `json:"last_benchmark,omitempty"`
	LastBenchmarkText string                    `json:"last_benchmark_text,omitempty"`
	BestStrategy      string                    `json:"best_strategy,omitempty"`
	Strategies        map[string]StrategyResult `json:"strategies"`
}

// ResultsStore manages thread-safe persistence of check and benchmark results.
type ResultsStore struct {
	mu   sync.RWMutex
	path string
	data ResultsFile
}

// NewResultsStore initializes a ResultsStore targeting path (e.g. results.json).
func NewResultsStore(path string) *ResultsStore {
	return &ResultsStore{
		path: path,
		data: ResultsFile{
			Strategies: make(map[string]StrategyResult),
		},
	}
}

// Load reads results.json from disk, returning an empty structure if missing.
func (s *ResultsStore) Load() (ResultsFile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.data = ResultsFile{Strategies: make(map[string]StrategyResult)}
			return cloneResultsFile(s.data), nil
		}
		return cloneResultsFile(s.data), err
	}

	var parsed ResultsFile
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return cloneResultsFile(s.data), err
	}
	if parsed.Strategies == nil {
		parsed.Strategies = make(map[string]StrategyResult)
	}
	s.data = parsed
	return cloneResultsFile(parsed), nil
}

// Get returns a deep copy of the current results state.
func (s *ResultsStore) Get() ResultsFile {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneResultsFile(s.data)
}

// Put records a completed strategy check, appends to history (capped at 20), and persists atomically.
func (s *ResultsStore) Put(fileName, name string, r Report) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.data.Strategies == nil {
		s.data.Strategies = make(map[string]StrategyResult)
	}

	existing := s.data.Strategies[fileName]
	existing.FileName = fileName
	if name != "" {
		existing.Name = name
	} else if existing.Name == "" {
		existing.Name = fileName
	}

	ts := r.Timestamp
	if ts == 0 {
		now := time.Now()
		ts = now.Unix()
		r.Timestamp = ts
		r.TimestampText = now.Format("02.01.2006 15:04")
	}
	existing.LastRun = ts
	existing.LastRunText = r.TimestampText
	existing.Report = r
	existing.History = append(existing.History, HistoryEntry{
		Timestamp: ts,
		Score:     r.Score,
		MaxScore:  r.MaxScore,
		AvgPingMs: r.AvgPingMs,
	})
	if len(existing.History) > maxHistoryEntries {
		existing.History = append([]HistoryEntry(nil), existing.History[len(existing.History)-maxHistoryEntries:]...)
	}

	s.data.Strategies[fileName] = existing
	s.data.UpdatedAt = ts
	return s.writeLocked()
}

// SetBenchmarkDone updates benchmark completion timestamp and winning strategy.
func (s *ResultsStore) SetBenchmarkDone(best string, ts time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data.BestStrategy = best
	s.data.LastBenchmark = ts.Unix()
	s.data.LastBenchmarkText = ts.Format("02.01.2006 15:04")
	s.data.UpdatedAt = ts.Unix()
	return s.writeLocked()
}

func (s *ResultsStore) writeLocked() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	bytes = append(bytes, '\n')

	tmpFile, err := os.CreateTemp(dir, "results.*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(bytes); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func cloneResultsFile(in ResultsFile) ResultsFile {
	out := in
	out.Strategies = make(map[string]StrategyResult, len(in.Strategies))
	for k, sr := range in.Strategies {
		cp := sr
		cp.History = append([]HistoryEntry(nil), sr.History...)
		cp.Report.Services = append([]ServiceResult(nil), sr.Report.Services...)
		cp.Report.Valorant = append([]ValorantResult(nil), sr.Report.Valorant...)
		cp.Report.Custom = append([]ServiceResult(nil), sr.Report.Custom...)
		out.Strategies[k] = cp
	}
	return out
}
