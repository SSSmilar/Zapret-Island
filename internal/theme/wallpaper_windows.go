//go:build windows

package theme

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

const spiGetDeskWallpaper = 0x0073

var (
	user32                  = windows.NewLazySystemDLL("user32.dll")
	procSystemParametersInf = user32.NewProc("SystemParametersInfoW")
)

// GetWallpaperPath retrieves the active desktop wallpaper file path via SystemParametersInfoW(SPI_GETDESKWALLPAPER),
// falling back to Windows' TranscodedWallpaper cache when needed.
func GetWallpaperPath() (string, error) {
	var buf [windows.MAX_PATH]uint16
	r1, _, err := procSystemParametersInf.Call(
		spiGetDeskWallpaper,
		uintptr(len(buf)),
		uintptr(unsafe.Pointer(&buf[0])),
		0,
	)
	if r1 != 0 {
		path := windows.UTF16ToString(buf[:])
		if path != "" {
			if _, statErr := os.Stat(path); statErr == nil {
				return path, nil
			}
		}
	}

	appData := os.Getenv("APPDATA")
	if appData != "" {
		transcoded := filepath.Join(appData, "Microsoft", "Windows", "Themes", "TranscodedWallpaper")
		if _, statErr := os.Stat(transcoded); statErr == nil {
			return transcoded, nil
		}
	}

	if err != nil && err != windows.ERROR_SUCCESS {
		return "", fmt.Errorf("SPI_GETDESKWALLPAPER: %w", err)
	}
	return "", fmt.Errorf("desktop wallpaper file not found")
}
