package runner

import (
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
)

// DirWatcher watches a directory for .bat file changes and triggers a debounced callback.
type DirWatcher struct {
	mu       sync.Mutex
	watcher  *fsnotify.Watcher
	dir      string
	onChange func()
	stopCh   chan struct{}
	closed   bool
}

// NewDirWatcher creates and starts a directory watcher for .bat files.
func NewDirWatcher(dir string, onChange func()) (*DirWatcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	dw := &DirWatcher{
		watcher:  w,
		onChange: onChange,
		stopCh:   make(chan struct{}),
	}

	if strings.TrimSpace(dir) != "" {
		_ = dw.UpdateDir(dir)
	}
	go dw.loop()
	return dw, nil
}

// UpdateDir switches the watched directory.
func (dw *DirWatcher) UpdateDir(dir string) error {
	dw.mu.Lock()
	defer dw.mu.Unlock()

	if dw.closed {
		return nil
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if dw.dir == absDir {
		return nil
	}
	if dw.dir != "" {
		_ = dw.watcher.Remove(dw.dir)
	}
	if err := dw.watcher.Add(absDir); err != nil {
		return err
	}
	dw.dir = absDir
	return nil
}

func (dw *DirWatcher) loop() {
	const debounceDelay = 300 * time.Millisecond
	var timer *time.Timer
	var timerCh <-chan time.Time

	resetTimer := func() {
		if timer == nil {
			timer = time.NewTimer(debounceDelay)
			timerCh = timer.C
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(debounceDelay)
		}
	}

	for {
		select {
		case <-dw.stopCh:
			if timer != nil {
				timer.Stop()
			}
			return
		case event, ok := <-dw.watcher.Events:
			if !ok {
				return
			}
			if strings.EqualFold(filepath.Ext(event.Name), ".bat") ||
				strings.EqualFold(filepath.Base(event.Name), "game_filter.enabled") {
				if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) != 0 {
					resetTimer()
				}
			}
		case _, ok := <-dw.watcher.Errors:
			if !ok {
				return
			}
		case <-timerCh:
			timerCh = nil
			timer = nil
			if dw.onChange != nil {
				dw.onChange()
			}
		}
	}
}

// Close stops watching and releases fsnotify resources.
func (dw *DirWatcher) Close() error {
	dw.mu.Lock()
	if dw.closed {
		dw.mu.Unlock()
		return nil
	}
	dw.closed = true
	close(dw.stopCh)
	dw.mu.Unlock()
	return dw.watcher.Close()
}
