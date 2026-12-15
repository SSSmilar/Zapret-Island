//go:build windows

package desktopwatch

import (
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const watcherTimerID = 1001

// Watcher monitors Windows foreground, minimize, and fullscreen state changes
// using SetWinEventHook and SHQueryUserNotificationState so Zapret Island is
// visible strictly on the desktop.
type Watcher struct {
	mu           sync.Mutex
	ownHWND      atomic.Uintptr
	visible      atomic.Bool
	manualHidden atomic.Bool
	onChange     func(visible bool)

	layoutMu   sync.Mutex
	onLayout   func(WindowLayout)
	lastRect   [4]int32
	hasRect    bool

	started  bool
	stopped  bool
	threadID uint32
	readyCh  chan struct{}
	doneCh   chan struct{}
}

// NewWatcher creates a desktop visibility watcher invoking onChange on transitions.
func NewWatcher(onChange func(visible bool)) *Watcher {
	w := &Watcher{
		onChange: onChange,
		readyCh:  make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
	return w
}

// SetOwnHWND sets the HWND of Zapret Island so foreground checks treat it properly.
func (w *Watcher) SetOwnHWND(hwnd uintptr) {
	w.ownHWND.Store(hwnd)
}

// SetLayoutCallback registers a listener invoked when the widget moves or resizes.
func (w *Watcher) SetLayoutCallback(cb func(WindowLayout)) {
	w.layoutMu.Lock()
	w.onLayout = cb
	w.layoutMu.Unlock()
}

// IsVisible returns the latest desktop visibility state.
func (w *Watcher) IsVisible() bool {
	return w.visible.Load()
}

// SetManualVisible forces visibility state from a tray Show/Hide action.
func (w *Watcher) SetManualVisible(show bool) {
	if show {
		w.manualHidden.Store(false)
		w.setVisible(true)
		if hwnd := w.ownHWND.Load(); hwnd != 0 {
			procSetForegroundWindow.Call(hwnd)
		}
	} else {
		w.manualHidden.Store(true)
		w.setVisible(false)
	}
}

// Start launches the Win32 event hook message loop on a dedicated OS thread.
func (w *Watcher) Start() {
	w.mu.Lock()
	if w.started {
		w.mu.Unlock()
		return
	}
	w.started = true
	w.mu.Unlock()

	go w.runLoop()
	<-w.readyCh
}

// Stop tears down WinEvent hooks and stops the watcher thread.
func (w *Watcher) Stop() {
	w.mu.Lock()
	if !w.started || w.stopped {
		w.mu.Unlock()
		return
	}
	w.stopped = true
	tid := w.threadID
	w.mu.Unlock()

	if tid != 0 {
		procPostThreadMessageW.Call(uintptr(tid), wmQuit, 0, 0)
	}
	<-w.doneCh
}

func (w *Watcher) runLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(w.doneCh)

	tid, _, _ := procGetCurrentThreadID.Call()
	w.mu.Lock()
	w.threadID = uint32(tid)
	w.mu.Unlock()

	eventProc := syscall.NewCallback(func(hook, event, hwnd, idObj, idChild, evtThread, evtTime uintptr) uintptr {
		w.evaluate()
		return 0
	})

	flags := uintptr(wineventOutOfContext | wineventSkipOwnProcess)
	hFg, _, _ := procSetWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0, eventProc, 0, 0, flags)
	hMinStart, _, _ := procSetWinEventHook.Call(eventSystemMinimizeStart, eventSystemMinimizeStart, 0, eventProc, 0, 0, flags)
	hMinEnd, _, _ := procSetWinEventHook.Call(eventSystemMinimizeEnd, eventSystemMinimizeEnd, 0, eventProc, 0, 0, flags)

	locProc := syscall.NewCallback(func(hook, event, hwnd, idObj, idChild, evtThread, evtTime uintptr) uintptr {
		if idObj == 0 && hwnd != 0 && hwnd == w.ownHWND.Load() && w.visible.Load() {
			w.emitLayoutIfChanged(hwnd)
		}
		return 0
	})
	ownPID := uintptr(windows.GetCurrentProcessId())
	hLoc, _, _ := procSetWinEventHook.Call(eventObjectLocationChange, eventObjectLocationChange, 0, locProc, ownPID, 0, wineventOutOfContext)

	// 500ms timer catches fullscreen transitions (SHQueryUserNotificationState) that do not fire foreground hooks.
	procSetTimer.Call(0, watcherTimerID, 500, 0)

	// Initial evaluation before signaling ready.
	initial := IsDesktopActive(w.ownHWND.Load(), true)
	w.visible.Store(initial)
	if w.onChange != nil {
		w.onChange(initial)
	}
	close(w.readyCh)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		if m.Message == wmTimer && m.WParam == watcherTimerID {
			w.evaluate()
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	procKillTimer.Call(0, watcherTimerID)
	if hFg != 0 {
		procUnhookWinEvent.Call(hFg)
	}
	if hMinStart != 0 {
		procUnhookWinEvent.Call(hMinStart)
	}
	if hMinEnd != 0 {
		procUnhookWinEvent.Call(hMinEnd)
	}
	if hLoc != 0 {
		procUnhookWinEvent.Call(hLoc)
	}
}

func (w *Watcher) emitLayoutIfChanged(hwnd uintptr) {
	var r rect
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return
	}
	cur := [4]int32{r.Left, r.Top, r.Right, r.Bottom}

	w.layoutMu.Lock()
	if w.hasRect && w.lastRect == cur {
		w.layoutMu.Unlock()
		return
	}
	w.lastRect = cur
	w.hasRect = true
	cb := w.onLayout
	w.layoutMu.Unlock()

	if cb != nil {
		cb(GetWindowLayout(hwnd))
	}
}

func (w *Watcher) evaluate() {
	cur := w.visible.Load()
	desktopActive := IsDesktopActive(w.ownHWND.Load(), cur)

	if !desktopActive {
		// Leaving the desktop clears any previous manual-hide override so returning
		// to the desktop later brings the widget back naturally.
		w.manualHidden.Store(false)
		w.setVisible(false)
		return
	}

	if w.manualHidden.Load() {
		w.setVisible(false)
		return
	}
	w.setVisible(true)
}

func (w *Watcher) setVisible(next bool) {
	prev := w.visible.Swap(next)
	if prev != next && w.onChange != nil {
		w.onChange(next)
	}
}
