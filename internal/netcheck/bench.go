package netcheck

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ErrBenchmarkBusy is returned when Start is called while another benchmark is already running.
var ErrBenchmarkBusy = errors.New("benchmark already running")

const (
	defaultStopDelay = 400 * time.Millisecond
	defaultInitDelay = 1500 * time.Millisecond
)

// Controller abstracts winws.exe lifecycle for testable automated benchmarking.
type Controller interface {
	Start(fileName string) error
	Stop() error
	ActiveFileName() string
	IsRunning() bool
}

// Progress reports live state of an automated benchmark run to the frontend.
type Progress struct {
	Running  bool    `json:"running"`
	Index    int     `json:"index"`
	Total    int     `json:"total"`
	FileName string  `json:"file_name"`
	Phase    string  `json:"phase"` // "stopping" | "starting" | "checking" | "done" | "error"
	Error    string  `json:"error,omitempty"`
	Result   *Report `json:"result,omitempty"`
}

// BenchSummary is emitted when a benchmark completes or is cancelled.
type BenchSummary struct {
	Cancelled bool              `json:"cancelled"`
	Best      string            `json:"best,omitempty"`
	Total     int               `json:"total"`
	Completed int               `json:"completed"`
	Results   map[string]Report `json:"results"`
}

// Benchmark orchestrates sequential testing of all strategies with cancellation and restoration.
type Benchmark struct {
	Ctrl       Controller
	Check      func(ctx context.Context, strategy string) Report
	Store      *ResultsStore
	OnProgress func(Progress)
	OnDone     func(BenchSummary)
	StopDelay  time.Duration
	InitDelay  time.Duration

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	current Progress
}

// IsRunning returns whether a benchmark loop is currently active.
func (b *Benchmark) IsRunning() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.running
}

// Current returns the latest benchmark progress snapshot.
func (b *Benchmark) Current() Progress {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.current
}

// Cancel requests cancellation of an active benchmark run.
func (b *Benchmark) Cancel() {
	b.mu.Lock()
	cancel := b.cancel
	b.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// Start begins benchmarking the provided strategy filenames in a background goroutine
// and restores the prior winws state once finished or cancelled.
func (b *Benchmark) Start(parent context.Context, files []string) error {
	return b.startInternal(parent, files, false, nil)
}

// StartKeepBest benchmarks all strategies and leaves the winning best strategy running
// upon completion, invoking onBestStarted with the chosen filename.
func (b *Benchmark) StartKeepBest(parent context.Context, files []string, onBestStarted func(bestFile string)) error {
	return b.startInternal(parent, files, true, onBestStarted)
}

func (b *Benchmark) startInternal(parent context.Context, files []string, keepBest bool, onBestStarted func(bestFile string)) error {
	if len(files) == 0 {
		return errors.New("no strategies to benchmark")
	}
	if b.Ctrl == nil || b.Check == nil {
		return errors.New("benchmark controller or checker is nil")
	}

	b.mu.Lock()
	if b.running {
		b.mu.Unlock()
		return ErrBenchmarkBusy
	}
	ctx, cancel := context.WithCancel(parent)
	b.running = true
	b.cancel = cancel
	b.current = Progress{Running: true, Total: len(files)}
	b.mu.Unlock()

	wasRunning := b.Ctrl.IsRunning()
	originalFile := b.Ctrl.ActiveFileName()
	fileList := append([]string(nil), files...)

	go b.run(ctx, fileList, wasRunning, originalFile, keepBest, onBestStarted)
	return nil
}

func (b *Benchmark) run(ctx context.Context, files []string, wasRunning bool, originalFile string, keepBest bool, onBestStarted func(bestFile string)) {
	stopDelay := b.StopDelay
	if stopDelay <= 0 {
		stopDelay = defaultStopDelay
	}
	initDelay := b.InitDelay
	if initDelay <= 0 {
		initDelay = defaultInitDelay
	}

	resultsMap := make(map[string]Report, len(files))
	completed := 0
	cancelled := false

	for idx, file := range files {
		if ctx.Err() != nil {
			cancelled = true
			break
		}

		b.emitProgress(Progress{
			Running:  true,
			Index:    idx + 1,
			Total:    len(files),
			FileName: file,
			Phase:    "stopping",
		})
		_ = b.Ctrl.Stop()
		if !sleepWithContext(ctx, stopDelay) {
			cancelled = true
			break
		}

		b.emitProgress(Progress{
			Running:  true,
			Index:    idx + 1,
			Total:    len(files),
			FileName: file,
			Phase:    "starting",
		})
		if err := b.Ctrl.Start(file); err != nil {
			b.emitProgress(Progress{
				Running:  true,
				Index:    idx + 1,
				Total:    len(files),
				FileName: file,
				Phase:    "error",
				Error:    err.Error(),
			})
			continue
		}
		if !sleepWithContext(ctx, initDelay) {
			cancelled = true
			break
		}

		b.emitProgress(Progress{
			Running:  true,
			Index:    idx + 1,
			Total:    len(files),
			FileName: file,
			Phase:    "checking",
		})

		rep := b.Check(ctx, file)
		if ctx.Err() != nil {
			cancelled = true
			break
		}

		name := strings.TrimSuffix(file, filepath.Ext(file))
		if b.Store != nil {
			_ = b.Store.Put(file, name, rep)
		}
		resultsMap[file] = rep
		completed++

		repCopy := rep
		b.emitProgress(Progress{
			Running:  true,
			Index:    idx + 1,
			Total:    len(files),
			FileName: file,
			Phase:    "done",
			Result:   &repCopy,
		})
	}

	if ctx.Err() != nil {
		cancelled = true
	}

	best := pickBestStrategy(files, resultsMap)
	if !cancelled && b.Store != nil {
		_ = b.Store.SetBenchmarkDone(best, time.Now())
	}

	if keepBest && !cancelled && best != "" {
		_ = b.Ctrl.Stop()
		time.Sleep(stopDelay)
		if err := b.Ctrl.Start(best); err == nil && onBestStarted != nil {
			onBestStarted(best)
		}
	} else if wasRunning && originalFile != "" {
		// Restore initial winws.exe state regardless of completion or cancellation.
		_ = b.Ctrl.Stop()
		time.Sleep(stopDelay)
		_ = b.Ctrl.Start(originalFile)
	} else {
		_ = b.Ctrl.Stop()
	}

	b.mu.Lock()
	b.running = false
	b.cancel = nil
	b.current = Progress{
		Running: false,
		Index:   completed,
		Total:   len(files),
		Phase:   "done",
	}
	b.mu.Unlock()

	if b.OnProgress != nil {
		b.OnProgress(b.Current())
	}
	if b.OnDone != nil {
		b.OnDone(BenchSummary{
			Cancelled: cancelled,
			Best:      best,
			Total:     len(files),
			Completed: completed,
			Results:   resultsMap,
		})
	}
}

func (b *Benchmark) emitProgress(p Progress) {
	b.mu.Lock()
	b.current = p
	b.mu.Unlock()
	if b.OnProgress != nil {
		b.OnProgress(p)
	}
}

func pickBestStrategy(order []string, results map[string]Report) string {
	bestFile := ""
	bestScore := -1
	bestPing := 0.0

	for _, f := range order {
		rep, ok := results[f]
		if !ok {
			continue
		}
		if rep.Score > bestScore {
			bestFile = f
			bestScore = rep.Score
			bestPing = rep.AvgPingMs
			continue
		}
		if rep.Score == bestScore && rep.AvgPingMs > 0 && (bestPing <= 0 || rep.AvgPingMs < bestPing) {
			bestFile = f
			bestPing = rep.AvgPingMs
		}
	}
	return bestFile
}
