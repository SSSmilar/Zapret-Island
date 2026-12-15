//go:build windows

package desktopwatch

import (
	"math"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procGetForegroundWindow     = user32.NewProc("GetForegroundWindow")
	procGetClassNameW           = user32.NewProc("GetClassNameW")
	procGetWindowTextW          = user32.NewProc("GetWindowTextW")
	procGetWindowThreadPID      = user32.NewProc("GetWindowThreadProcessId")
	procIsWindowVisible         = user32.NewProc("IsWindowVisible")
	procShowWindow              = user32.NewProc("ShowWindow")
	procIsIconic                = user32.NewProc("IsIconic")
	procGetWindowLongPtrW       = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW       = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos            = user32.NewProc("SetWindowPos")
	procSetWindowRgn            = user32.NewProc("SetWindowRgn")
	procGetWindowRect           = user32.NewProc("GetWindowRect")
	procGetDpiForWindow         = user32.NewProc("GetDpiForWindow")
	procMonitorFromWindow       = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW         = user32.NewProc("GetMonitorInfoW")
	procEnumWindows             = user32.NewProc("EnumWindows")
	procSetWinEventHook         = user32.NewProc("SetWinEventHook")
	procUnhookWinEvent          = user32.NewProc("UnhookWinEvent")
	procGetMessageW             = user32.NewProc("GetMessageW")
	procTranslateMessage        = user32.NewProc("TranslateMessage")
	procDispatchMessageW        = user32.NewProc("DispatchMessageW")
	procPostThreadMessageW      = user32.NewProc("PostThreadMessageW")
	procSetTimer                = user32.NewProc("SetTimer")
	procKillTimer               = user32.NewProc("KillTimer")
	procRegisterClassExW        = user32.NewProc("RegisterClassExW")
	procCreateWindowExW         = user32.NewProc("CreateWindowExW")
	procDestroyWindow           = user32.NewProc("DestroyWindow")
	procDefWindowProcW          = user32.NewProc("DefWindowProcW")
	procPostMessageW            = user32.NewProc("PostMessageW")
	procPostQuitMessage         = user32.NewProc("PostQuitMessage")
	procCreatePopupMenu         = user32.NewProc("CreatePopupMenu")
	procAppendMenuW             = user32.NewProc("AppendMenuW")
	procDestroyMenu             = user32.NewProc("DestroyMenu")
	procTrackPopupMenuEx        = user32.NewProc("TrackPopupMenuEx")
	procSetForegroundWindow     = user32.NewProc("SetForegroundWindow")
	procGetCursorPos            = user32.NewProc("GetCursorPos")
	procDestroyIcon             = user32.NewProc("DestroyIcon")
	procCreateIconIndirect      = user32.NewProc("CreateIconIndirect")
	procSHQueryUserNotifState   = shell32.NewProc("SHQueryUserNotificationState")
	procShellNotifyIconW        = shell32.NewProc("Shell_NotifyIconW")
	procDwmGetWindowAttribute     = dwmapi.NewProc("DwmGetWindowAttribute")
	procDwmSetWindowAttribute     = dwmapi.NewProc("DwmSetWindowAttribute")
	procCreateDIBSection          = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap              = gdi32.NewProc("CreateBitmap")
	procCreateRoundRectRgn        = gdi32.NewProc("CreateRoundRectRgn")
	procDeleteObject              = gdi32.NewProc("DeleteObject")
	procGetCurrentThreadID      = kernel32.NewProc("GetCurrentThreadId")
	procGetModuleHandleW        = kernel32.NewProc("GetModuleHandleW")
)

const (
	eventSystemForeground     = 0x0003
	eventSystemMinimizeStart  = 0x0016
	eventSystemMinimizeEnd    = 0x0017
	eventObjectLocationChange = 0x800B
	wineventOutOfContext      = 0x0000
	wineventSkipOwnProcess    = 0x0002

	qunsAcceptsNotifications = 5

	gwlStyle       = -16
	gwlExStyle     = -20
	wsCaption      = 0x00C00000
	wsBorder       = 0x00800000
	wsDlgFrame     = 0x00400000
	wsThickFrame   = 0x00040000
	wsPopup        = 0x80000000
	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000

	swHide = 0
	swShow = 5

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020

	dwmwaNCRenderingPolicy = 2
	dwmncrpDisabled        = 1
	dwmwaCloaked           = 14

	monitorDefaultToNearest = 2

	wmNull      = 0x0000
	wmDestroy   = 0x0002
	wmClose     = 0x0010
	wmQuit      = 0x0012
	wmTimer     = 0x0113
	wmCommand   = 0x0111
	wmLButtonUp = 0x0202
	wmRButtonUp = 0x0205
	wmUser      = 0x0400

	nimAdd        = 0x00000000
	nimModify     = 0x00000001
	nimDelete     = 0x00000002
	nifMessage    = 0x00000001
	nifIcon       = 0x00000002
	nifTip        = 0x00000004
	mfString      = 0x00000000
	mfSeparator   = 0x00000800
	mfPopup       = 0x00000010
	mfChecked     = 0x00000008
	mfGrayed      = 0x00000001
	tpmRightAlign = 0x0008
	tpmBottomAlign = 0x0020
	tpmReturnCmd  = 0x0100
)

type point struct {
	X int32
	Y int32
}

type rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type monitorInfo struct {
	CbSize    uint32
	RcMonitor rect
	RcWork    rect
	DwFlags   uint32
}

// WindowLayout holds DPI-aware logical coordinates of the widget relative to its current monitor.
type WindowLayout struct {
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	Width         float64 `json:"width"`
	Height        float64 `json:"height"`
	MonitorWidth  float64 `json:"monitor_width"`
	MonitorHeight float64 `json:"monitor_height"`
	Scale         float64 `json:"scale"`
}

type msg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type wndClassExW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UTimeoutOrVer    uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

// FindOwnWindow locates the top-level window owned by the current process (matching title if non-empty).
func FindOwnWindow(title string) uintptr {
	ownPID := windows.GetCurrentProcessId()
	var found uintptr

	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != ownPID {
			return 1
		}
		if title != "" {
			winTitle := getWindowText(hwnd)
			if strings.EqualFold(winTitle, title) {
				found = hwnd
				return 0
			}
			return 1
		}
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis != 0 {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}

// ConfigurePopupWindow disables DWM non-client rendering (shadow/border) and enforces
// WS_POPUP without caption/thickframe/border/dlgframe.
func ConfigurePopupWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	policy := uint32(dwmncrpDisabled)
	procDwmSetWindowAttribute.Call(
		hwnd,
		dwmwaNCRenderingPolicy,
		uintptr(unsafe.Pointer(&policy)),
		unsafe.Sizeof(policy),
	)

	styleIdx := int32(gwlStyle)
	curStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(styleIdx))
	stripMask := uintptr(wsCaption | wsThickFrame | wsBorder | wsDlgFrame)
	newStyle := (curStyle &^ stripMask) | uintptr(wsPopup)
	if newStyle != curStyle {
		procSetWindowLongPtrW.Call(hwnd, uintptr(styleIdx), newStyle)
		procSetWindowPos.Call(
			hwnd,
			0,
			0, 0, 0, 0,
			swpFrameChanged|swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate,
		)
	}
}

// ApplyWindowShape physically clips hwnd using CreateRoundRectRgn + SetWindowRgn
// with DPI-scaled diameter (2 * radiusDIP) for the card or height for the pill.
func ApplyWindowShape(hwnd uintptr, isPill bool, radiusDIP int) {
	if hwnd == 0 {
		return
	}
	var wr rect
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))
	if ok == 0 {
		return
	}
	w := wr.Right - wr.Left
	h := wr.Bottom - wr.Top
	if w <= 0 || h <= 0 {
		return
	}

	dpi := uint32(96)
	if d, _, _ := procGetDpiForWindow.Call(hwnd); d > 0 {
		dpi = uint32(d)
	}

	var diam int32
	if isPill {
		diam = h
	} else {
		if radiusDIP <= 0 {
			radiusDIP = 28
		}
		diam = int32(math.Round(float64(radiusDIP) * 2.0 * float64(dpi) / 96.0))
	}

	rgn, _, _ := procCreateRoundRectRgn.Call(
		0,
		0,
		uintptr(w+1),
		uintptr(h+1),
		uintptr(diam),
		uintptr(diam),
	)
	if rgn == 0 {
		return
	}
	ret, _, _ := procSetWindowRgn.Call(hwnd, rgn, 1)
	if ret == 0 {
		procDeleteObject.Call(rgn)
	}
}

// GetWindowLayout returns logical (DPI-scaled) window coordinates relative to its active monitor.
func GetWindowLayout(hwnd uintptr) WindowLayout {
	layout := WindowLayout{
		MonitorWidth:  1920,
		MonitorHeight: 1080,
		Scale:         1,
	}
	if hwnd == 0 {
		return layout
	}

	var wr rect
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))
	if ok == 0 {
		return layout
	}

	dpi := uint32(96)
	if d, _, _ := procGetDpiForWindow.Call(hwnd); d > 0 {
		dpi = uint32(d)
	}
	scale := float64(dpi) / 96.0
	if scale <= 0 {
		scale = 1
	}

	var monLeft, monTop int32
	monW := int32(1920)
	monH := int32(1080)
	hMon, _, _ := procMonitorFromWindow.Call(hwnd, monitorDefaultToNearest)
	if hMon != 0 {
		var mi monitorInfo
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		mOk, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
		if mOk != 0 {
			monLeft = mi.RcMonitor.Left
			monTop = mi.RcMonitor.Top
			monW = mi.RcMonitor.Right - mi.RcMonitor.Left
			monH = mi.RcMonitor.Bottom - mi.RcMonitor.Top
		}
	}

	return WindowLayout{
		X:             float64(wr.Left-monLeft) / scale,
		Y:             float64(wr.Top-monTop) / scale,
		Width:         float64(wr.Right-wr.Left) / scale,
		Height:        float64(wr.Bottom-wr.Top) / scale,
		MonitorWidth:  float64(monW) / scale,
		MonitorHeight: float64(monH) / scale,
		Scale:         scale,
	}
}

// SetHideFromTaskbar toggles WS_EX_TOOLWINDOW / WS_EX_APPWINDOW on hwnd so the widget
// can live strictly on the desktop + system tray without appearing in the Windows taskbar.
func SetHideFromTaskbar(hwnd uintptr, hide bool) {
	if hwnd == 0 {
		return
	}
	exStyleIdx := int32(gwlExStyle)
	curEx, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(exStyleIdx))

	var nextEx uintptr
	if hide {
		nextEx = (curEx | uintptr(wsExToolWindow)) &^ uintptr(wsExAppWindow)
	} else {
		nextEx = (curEx &^ uintptr(wsExToolWindow)) | uintptr(wsExAppWindow)
	}
	if nextEx == curEx {
		return
	}

	vis, _, _ := procIsWindowVisible.Call(hwnd)
	if vis != 0 {
		procShowWindow.Call(hwnd, swHide)
	}
	procSetWindowLongPtrW.Call(hwnd, uintptr(exStyleIdx), nextEx)
	procSetWindowPos.Call(
		hwnd,
		0,
		0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChanged,
	)
	ConfigurePopupWindow(hwnd)
	if vis != 0 {
		procShowWindow.Call(hwnd, swShow)
	}
}

// IsFullscreenOrBusy returns true when SHQueryUserNotificationState reports a fullscreen
// or presentation/D3D exclusive state (anything != QUNS_ACCEPTS_NOTIFICATIONS).
func IsFullscreenOrBusy() bool {
	var state uint32
	hr, _, _ := procSHQueryUserNotifState.Call(uintptr(unsafe.Pointer(&state)))
	if hr != 0 {
		return false
	}
	return state != qunsAcceptsNotifications
}

// IsDesktopActive returns true only when the user is on the Windows desktop
// (foreground is Progman/WorkerW, or all user application windows are minimized)
// and no fullscreen app is active.
func IsDesktopActive(ownHWND uintptr, currentlyVisible bool) bool {
	if IsFullscreenOrBusy() {
		return false
	}

	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return AreAllUserWindowsMinimized(ownHWND)
	}

	if ownHWND != 0 && fg == ownHWND {
		return currentlyVisible
	}
	var fgPID uint32
	procGetWindowThreadPID.Call(fg, uintptr(unsafe.Pointer(&fgPID)))
	if fgPID == windows.GetCurrentProcessId() {
		return currentlyVisible
	}

	cls := getWindowClassName(fg)
	switch cls {
	case "Progman", "WorkerW":
		return true
	case "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		return AreAllUserWindowsMinimized(ownHWND)
	default:
		return false
	}
}

// AreAllUserWindowsMinimized returns true if no visible, non-minimized, non-cloaked user app window exists.
func AreAllUserWindowsMinimized(ownHWND uintptr) bool {
	ownPID := windows.GetCurrentProcessId()
	hasActiveApp := false

	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if ownHWND != 0 && hwnd == ownHWND {
			return 1
		}
		var pid uint32
		procGetWindowThreadPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == ownPID {
			return 1
		}
		vis, _, _ := procIsWindowVisible.Call(hwnd)
		if vis == 0 {
			return 1
		}
		iconic, _, _ := procIsIconic.Call(hwnd)
		if iconic != 0 {
			return 1
		}
		exStyleIdx := int32(gwlExStyle)
		exStyle, _, _ := procGetWindowLongPtrW.Call(hwnd, uintptr(exStyleIdx))
		if exStyle&wsExToolWindow != 0 {
			return 1
		}
		if isWindowCloaked(hwnd) {
			return 1
		}
		var r rect
		ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		if ok == 0 || (r.Right-r.Left) <= 1 || (r.Bottom-r.Top) <= 1 {
			return 1
		}

		cls := getWindowClassName(hwnd)
		switch cls {
		case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd",
			"Windows.UI.Core.CoreWindow", "ForegroundStaging", "ApplicationManager_DesktopShellWindow":
			return 1
		}

		hasActiveApp = true
		return 0
	})

	procEnumWindows.Call(cb, 0)
	return !hasActiveApp
}

func isWindowCloaked(hwnd uintptr) bool {
	var cloaked uint32
	hr, _, _ := procDwmGetWindowAttribute.Call(
		hwnd,
		dwmwaCloaked,
		uintptr(unsafe.Pointer(&cloaked)),
		unsafe.Sizeof(cloaked),
	)
	return hr == 0 && cloaked != 0
}

func getWindowClassName(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func getWindowText(hwnd uintptr) string {
	var buf [256]uint16
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}
