//go:build windows

package desktopwatch

import (
	"fmt"
	"math"
	"unsafe"
)

// TrayStatus represents the visual status color of the system tray icon.
type TrayStatus int

const (
	TrayStatusOff TrayStatus = iota
	TrayStatusWarn
	TrayStatusOK
)

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

// CreateStatusIcon renders a crisp 32x32 ARGB dark-glass status icon via Win32 GDI.
func CreateStatusIcon(status TrayStatus) (uintptr, error) {
	const size = 32

	var coreR, coreG, coreB byte
	switch status {
	case TrayStatusOK:
		coreR, coreG, coreB = 34, 197, 94 // Emerald #22C55E
	case TrayStatusWarn:
		coreR, coreG, coreB = 245, 158, 11 // Amber #F59E0B
	default:
		coreR, coreG, coreB = 239, 68, 68 // Crimson #EF4444
	}

	var bmi bitmapInfoHeader
	bmi.BiSize = uint32(unsafe.Sizeof(bmi))
	bmi.BiWidth = size
	bmi.BiHeight = -size // top-down DIB
	bmi.BiPlanes = 1
	bmi.BiBitCount = 32
	bmi.BiCompression = 0 // BI_RGB

	var bitsPtr unsafe.Pointer
	hColor, _, err := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&bmi)),
		0, // DIB_RGB_COLORS
		uintptr(unsafe.Pointer(&bitsPtr)),
		0,
		0,
	)
	if hColor == 0 || bitsPtr == nil {
		return 0, fmt.Errorf("CreateDIBSection: %v", err)
	}
	defer procDeleteObject.Call(hColor)

	pixels := unsafe.Slice((*byte)(bitsPtr), size*size*4)
	cx := float64(size-1) / 2.0
	cy := float64(size-1) / 2.0

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx := float64(x) - cx
			dy := float64(y) - cy
			dist := math.Hypot(dx, dy)

			var r, g, b, a float64
			switch {
			case dist <= 7.5:
				// Bright status core
				r, g, b, a = float64(coreR), float64(coreG), float64(coreB), 255
			case dist <= 8.5:
				// Anti-aliased transition between core and dark glass body
				t := dist - 7.5
				r = float64(coreR)*(1-t) + 18*t
				g = float64(coreG)*(1-t) + 18*t
				b = float64(coreB)*(1-t) + 22*t
				a = 245
			case dist <= 13.0:
				// Dark glass outer ring
				r, g, b, a = 18, 18, 22, 235
			case dist <= 14.2:
				// Subtle translucent border
				r, g, b, a = 255, 255, 255, 110
			case dist <= 15.2:
				t := 1.0 - (dist - 14.2)
				if t < 0 {
					t = 0
				}
				r, g, b, a = 255, 255, 255, 110*t
			default:
				r, g, b, a = 0, 0, 0, 0
			}

			// Premultiplied BGRA for Win32 32-bit alpha icons
			alpha := a / 255.0
			idx := (y*size + x) * 4
			pixels[idx+0] = byte(b * alpha)
			pixels[idx+1] = byte(g * alpha)
			pixels[idx+2] = byte(r * alpha)
			pixels[idx+3] = byte(a)
		}
	}

	hMask, _, _ := procCreateBitmap.Call(size, size, 1, 1, 0)
	if hMask == 0 {
		return 0, fmt.Errorf("CreateBitmap mask failed")
	}
	defer procDeleteObject.Call(hMask)

	ii := iconInfo{
		FIcon:    1,
		HbmMask:  hMask,
		HbmColor: hColor,
	}
	hIcon, _, err := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	if hIcon == 0 {
		return 0, fmt.Errorf("CreateIconIndirect: %v", err)
	}
	return hIcon, nil
}
