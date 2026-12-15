//go:build windows

package theme

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// GetWindowsAccent reads Windows DWM AccentColor (ABGR) or falls back to ColorizationColor (ARGB).
func GetWindowsAccent() (RGB, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\DWM`, registry.QUERY_VALUE)
	if err != nil {
		return RGB{}, fmt.Errorf("open DWM key: %w", err)
	}
	defer key.Close()

	if val, _, err := key.GetIntegerValue("AccentColor"); err == nil {
		return abgrToRGB(uint32(val)), nil
	}
	if val, _, err := key.GetIntegerValue("ColorizationColor"); err == nil {
		return argbToRGB(uint32(val)), nil
	}
	return RGB{}, fmt.Errorf("no Windows DWM accent color value found")
}

// abgrToRGB unpacks Windows DWORD ABGR (0xAABBGGRR) into RGB.
func abgrToRGB(abgr uint32) RGB {
	return RGB{
		R: uint8(abgr & 0xFF),
		G: uint8((abgr >> 8) & 0xFF),
		B: uint8((abgr >> 16) & 0xFF),
	}
}

// argbToRGB unpacks Windows DWORD ARGB (0xAARRGGBB) into RGB.
func argbToRGB(argb uint32) RGB {
	return RGB{
		R: uint8((argb >> 16) & 0xFF),
		G: uint8((argb >> 8) & 0xFF),
		B: uint8(argb & 0xFF),
	}
}
