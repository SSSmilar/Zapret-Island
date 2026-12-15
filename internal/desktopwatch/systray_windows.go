//go:build windows

package desktopwatch

import (
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	trayCallbackMsg = wmUser + 1
	trayIconID      = 1

	cmdToggleShow = 1001
	cmdToggleRun  = 1002
	cmdExit       = 1003
	cmdStratBase  = 2000
)

// TrayStrategyItem represents a strategy entry in the tray submenu.
type TrayStrategyItem struct {
	Name     string
	FileName string
	Active   bool
}

// TrayCallbacks defines handlers invoked from system tray interactions.
type TrayCallbacks struct {
	OnToggleShow     func()
	OnToggleActive   func()
	OnSelectStrategy func(fileName string)
	OnExit           func()
	IsRunning        func() bool
	GetStrategies    func() []TrayStrategyItem
}

// Tray manages a pure-Go Win32 Shell_NotifyIconW system tray icon and context menu.
type Tray struct {
	mu        sync.Mutex
	cb        TrayCallbacks
	hwnd      uintptr
	icons     map[TrayStatus]uintptr
	curStatus TrayStatus
	curTip    string
	started   bool
	stopped   bool
	readyCh   chan struct{}
	doneCh    chan struct{}
}

// NewTray creates a system tray controller.
func NewTray(cb TrayCallbacks) *Tray {
	return &Tray{
		cb:      cb,
		icons:   make(map[TrayStatus]uintptr),
		curTip:  "Zapret Island",
		readyCh: make(chan struct{}),
		doneCh:  make(chan struct{}),
	}
}

// Start creates the hidden message window and registers the tray icon.
func (t *Tray) Start() {
	t.mu.Lock()
	if t.started {
		t.mu.Unlock()
		return
	}
	t.started = true
	t.mu.Unlock()

	go t.runLoop()
	<-t.readyCh
}

// SetStatus updates the tray icon color and hover tooltip.
func (t *Tray) SetStatus(status TrayStatus, tooltip string) {
	t.mu.Lock()
	t.curStatus = status
	if tooltip != "" {
		t.curTip = tooltip
	}
	hwnd := t.hwnd
	hIcon := t.icons[status]
	tip := t.curTip
	t.mu.Unlock()

	if hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = trayIconID
	nid.UFlags = nifIcon | nifTip
	nid.HIcon = hIcon
	copyUTF16(nid.SzTip[:], tip)
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

// Stop removes the tray icon and shuts down the tray message loop.
func (t *Tray) Stop() {
	t.mu.Lock()
	if !t.started || t.stopped {
		t.mu.Unlock()
		return
	}
	t.stopped = true
	hwnd := t.hwnd
	t.mu.Unlock()

	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	<-t.doneCh
}

func (t *Tray) runLoop() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(t.doneCh)

	for _, st := range []TrayStatus{TrayStatusOff, TrayStatusWarn, TrayStatusOK} {
		if h, err := CreateStatusIcon(st); err == nil {
			t.icons[st] = h
		}
	}

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	className, _ := windows.UTF16PtrFromString("ZapretIslandTrayWindow")
	winName, _ := windows.UTF16PtrFromString("ZapretIslandTray")

	wndProc := windows.NewCallback(func(hwnd, message, wParam, lParam uintptr) uintptr {
		switch uint32(message) {
		case trayCallbackMsg:
			switch uint32(lParam) {
			case wmLButtonUp:
				if t.cb.OnToggleShow != nil {
					go t.cb.OnToggleShow()
				}
			case wmRButtonUp:
				t.showContextMenu(hwnd)
			}
			return 0
		case wmClose:
			procDestroyWindow.Call(hwnd)
			return 0
		case wmDestroy:
			procPostQuitMessage.Call(0)
			return 0
		}
		ret, _, _ := procDefWindowProcW.Call(hwnd, message, wParam, lParam)
		return ret
	})

	wc := wndClassExW{
		CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
		LpfnWndProc:   wndProc,
		HInstance:     hInstance,
		LpszClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(winName)),
		0,
		0, 0, 0, 0,
		0, 0, hInstance, 0,
	)

	t.mu.Lock()
	t.hwnd = hwnd
	status := t.curStatus
	tip := t.curTip
	hIcon := t.icons[status]
	t.mu.Unlock()

	if hwnd != 0 {
		var nid notifyIconDataW
		nid.CbSize = uint32(unsafe.Sizeof(nid))
		nid.HWnd = hwnd
		nid.UID = trayIconID
		nid.UFlags = nifMessage | nifIcon | nifTip
		nid.UCallbackMessage = trayCallbackMsg
		nid.HIcon = hIcon
		copyUTF16(nid.SzTip[:], tip)
		procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
	}

	close(t.readyCh)

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	if hwnd != 0 {
		var nid notifyIconDataW
		nid.CbSize = uint32(unsafe.Sizeof(nid))
		nid.HWnd = hwnd
		nid.UID = trayIconID
		procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
	}
	for _, h := range t.icons {
		if h != 0 {
			procDestroyIcon.Call(h)
		}
	}
}

func (t *Tray) showContextMenu(hwnd uintptr) {
	hMenu, _, _ := procCreatePopupMenu.Call()
	if hMenu == 0 {
		return
	}
	defer procDestroyMenu.Call(hMenu)

	appendMenuString(hMenu, mfString, cmdToggleShow, "Показать / Скрыть")

	toggleLabel := "Включить"
	if t.cb.IsRunning != nil && t.cb.IsRunning() {
		toggleLabel = "Выключить"
	}
	appendMenuString(hMenu, mfString, cmdToggleRun, toggleLabel)
	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)

	var strategies []TrayStrategyItem
	if t.cb.GetStrategies != nil {
		strategies = t.cb.GetStrategies()
	}

	hSub, _, _ := procCreatePopupMenu.Call()
	if hSub != 0 {
		if len(strategies) == 0 {
			appendMenuString(hSub, mfString|mfGrayed, 0, "Нет стратегий")
		} else {
			for i, st := range strategies {
				flags := uintptr(mfString)
				if st.Active {
					flags |= mfChecked
				}
				appendMenuString(hSub, flags, uintptr(cmdStratBase+i), st.Name)
			}
		}
		subTitle, _ := windows.UTF16PtrFromString("Стратегии")
		procAppendMenuW.Call(hMenu, mfPopup, hSub, uintptr(unsafe.Pointer(subTitle)))
	}

	procAppendMenuW.Call(hMenu, mfSeparator, 0, 0)
	appendMenuString(hMenu, mfString, cmdExit, "Выход")

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(hwnd)

	cmd, _, _ := procTrackPopupMenuEx.Call(
		hMenu,
		tpmRightAlign|tpmBottomAlign|tpmReturnCmd,
		uintptr(pt.X),
		uintptr(pt.Y),
		hwnd,
		0,
	)
	procPostMessageW.Call(hwnd, wmNull, 0, 0)

	switch {
	case cmd == cmdToggleShow:
		if t.cb.OnToggleShow != nil {
			go t.cb.OnToggleShow()
		}
	case cmd == cmdToggleRun:
		if t.cb.OnToggleActive != nil {
			go t.cb.OnToggleActive()
		}
	case cmd == cmdExit:
		if t.cb.OnExit != nil {
			go t.cb.OnExit()
		}
	case cmd >= cmdStratBase && int(cmd-cmdStratBase) < len(strategies):
		chosen := strategies[int(cmd-cmdStratBase)]
		if t.cb.OnSelectStrategy != nil {
			go t.cb.OnSelectStrategy(chosen.FileName)
		}
	}
}

func appendMenuString(hMenu, flags, id uintptr, label string) {
	ptr, err := windows.UTF16PtrFromString(label)
	if err != nil {
		return
	}
	procAppendMenuW.Call(hMenu, flags, id, uintptr(unsafe.Pointer(ptr)))
}

func copyUTF16(dst []uint16, s string) {
	u16, err := windows.UTF16FromString(s)
	if err != nil {
		return
	}
	n := len(u16)
	if n > len(dst) {
		n = len(dst)
		u16[n-1] = 0
	}
	copy(dst, u16[:n])
}
