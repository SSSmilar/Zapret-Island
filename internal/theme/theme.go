package theme

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"zapret-island/internal/config"
)

// RGB represents an 8-bit sRGB color.
type RGB struct {
	R uint8 `json:"r"`
	G uint8 `json:"g"`
	B uint8 `json:"b"`
}

// Hex formats RGB as #RRGGBB.
func (c RGB) Hex() string {
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
}

// CSV formats RGB as "r, g, b" for the CSS --accent-rgb variable.
func (c RGB) CSV() string {
	return fmt.Sprintf("%d, %d, %d", c.R, c.G, c.B)
}

// ParseHex parses a #RRGGBB or RRGGBB hex color string.
func ParseHex(s string) (RGB, error) {
	clean := strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(clean) == 3 {
		clean = string([]byte{clean[0], clean[0], clean[1], clean[1], clean[2], clean[2]})
	}
	if len(clean) != 6 {
		return RGB{}, fmt.Errorf("invalid hex color %q", s)
	}
	v, err := strconv.ParseUint(clean, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("invalid hex color %q: %w", s, err)
	}
	return RGB{
		R: uint8((v >> 16) & 0xFF),
		G: uint8((v >> 8) & 0xFF),
		B: uint8(v & 0xFF),
	}, nil
}

// Info describes the resolved active accent theme for the frontend.
type Info struct {
	Mode            string  `json:"mode"`
	Source          string  `json:"source"` // "wallpaper" | "windows" | "manual" | "fallback"
	AccentHex       string  `json:"accent_hex"`
	AccentRGB       string  `json:"accent_rgb"`
	WallpaperPath   string  `json:"wallpaper_path,omitempty"`
	GlassOpacity    float64 `json:"glass_opacity"`
	GlassTint       float64 `json:"glass_tint"`
	GlassBlur       int     `json:"glass_blur"`
	GlassStyle      string  `json:"glass_style"`
	AnimSpeed       float64 `json:"anim_speed"`
	HideFromTaskbar bool    `json:"hide_from_taskbar"`
	Preset          string  `json:"preset,omitempty"`
}

// Resolver resolves accent colors from wallpaper, Windows DWM registry, or manual config,
// caching wallpaper extraction and downscaled wallpaper preview by path and modification time.
type Resolver struct {
	mu           sync.Mutex
	cachedPath   string
	cachedMod    time.Time
	cachedAccent RGB
	cachedValid  bool

	wpPreviewPath string
	wpPreviewMod  time.Time
	wpPreviewData string
}

// NewResolver creates a theme Resolver.
func NewResolver() *Resolver {
	return &Resolver{}
}

// RefreshWallpaper clears cached wallpaper color and preview data URL.
func (r *Resolver) RefreshWallpaper() {
	r.mu.Lock()
	r.cachedPath = ""
	r.cachedMod = time.Time{}
	r.cachedValid = false
	r.wpPreviewPath = ""
	r.wpPreviewMod = time.Time{}
	r.wpPreviewData = ""
	r.mu.Unlock()
}

// Resolve determines the active theme Info based on cfg.Mode.
func (r *Resolver) Resolve(cfg config.ThemeConfig) Info {
	fallbackRGB, err := ParseHex(cfg.AccentHex)
	if err != nil {
		fallbackRGB = RGB{R: 56, G: 189, B: 248}
	}

	info := Info{
		Mode:            cfg.Mode,
		Source:          "fallback",
		AccentHex:       fallbackRGB.Hex(),
		AccentRGB:       fallbackRGB.CSV(),
		GlassOpacity:    cfg.GlassOpacity,
		GlassTint:       cfg.GlassTint,
		GlassBlur:       cfg.GlassBlur,
		GlassStyle:      "smooth",
		AnimSpeed:       cfg.AnimSpeed,
		HideFromTaskbar: cfg.HideFromTaskbar,
		Preset:          cfg.Preset,
	}

	switch cfg.Mode {
	case "manual":
		info.Source = "manual"
		return info

	case "windows":
		if c, err := GetWindowsAccent(); err == nil {
			info.Source = "windows"
			info.AccentHex = c.Hex()
			info.AccentRGB = c.CSV()
		}
		return info

	default: // "wallpaper"
		info.Mode = "wallpaper"
		wpPath, wpErr := GetWallpaperPath()
		if wpErr == nil && wpPath != "" {
			info.WallpaperPath = wpPath
			if c, ok := r.resolveWallpaperColor(wpPath); ok {
				info.Source = "wallpaper"
				info.AccentHex = c.Hex()
				info.AccentRGB = c.CSV()
				return info
			}
		}
		if c, err := GetWindowsAccent(); err == nil {
			info.Source = "windows"
			info.AccentHex = c.Hex()
			info.AccentRGB = c.CSV()
		}
		return info
	}
}

func (r *Resolver) resolveWallpaperColor(path string) (RGB, bool) {
	stat, err := os.Stat(path)
	if err != nil {
		return RGB{}, false
	}
	modTime := stat.ModTime()

	r.mu.Lock()
	if r.cachedValid && r.cachedPath == path && r.cachedMod.Equal(modTime) {
		c := r.cachedAccent
		r.mu.Unlock()
		return c, true
	}
	r.mu.Unlock()

	c, err := ExtractAccentFromFile(path)
	if err != nil {
		return RGB{}, false
	}

	r.mu.Lock()
	r.cachedPath = path
	r.cachedMod = modTime
	r.cachedAccent = c
	r.cachedValid = true
	r.mu.Unlock()
	return c, true
}
