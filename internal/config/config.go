package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// ValorantServer defines a configurable Valorant regional probe endpoint.
type ValorantServer struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Region  string `json:"region"`
	Host    string `json:"host"`
	TCPPort int    `json:"tcp_port"`
	Note    string `json:"note,omitempty"`
}

// ServiceProbe defines a configurable TLS/HTTP service check.
type ServiceProbe struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	URLs         []string `json:"urls"`
	RequireTLS13 bool     `json:"require_tls13,omitempty"`
	Core         bool     `json:"core,omitempty"`
}

// ThemeConfig stores dynamic glass and accent appearance settings.
type ThemeConfig struct {
	Mode            string  `json:"mode"` // "wallpaper" | "windows" | "manual"
	AccentHex       string  `json:"accent_hex"`
	GlassOpacity    float64 `json:"glass_opacity"`
	GlassTint       float64 `json:"glass_tint"`
	GlassBlur       int     `json:"glass_blur"`  // 0..64 px
	GlassStyle      string  `json:"glass_style"` // "smooth"
	AnimSpeed       float64 `json:"anim_speed"`  // 0 | 0.5 | 1 | 1.5
	HideFromTaskbar bool    `json:"hide_from_taskbar"`
	Preset          string  `json:"preset"`
}

// Supported Windows Task Scheduler autostart modes stored in config.json.
const (
	AutostartOff  = "off"
	AutostartLast = "last"
	AutostartBest = "auto_best"
)

// Config holds portable application configuration saved next to the binary.
type Config struct {
	ZapretDir       string           `json:"zapret_dir"`
	LastStrategy    string           `json:"last_strategy"`
	AutoStart       bool             `json:"auto_start"`
	AutostartMode   string           `json:"autostart_mode"`
	GameFilter      string           `json:"game_filter"`
	CustomDomains   []string         `json:"custom_domains"`
	StunServers     []string         `json:"stun_servers"`
	GeneralPingHost string           `json:"general_ping_host"`
	Services        []ServiceProbe   `json:"services"`
	ValorantServers []ValorantServer `json:"valorant_servers"`
	Theme           ThemeConfig      `json:"theme"`
}

// AppDir returns the directory next to the running executable, falling back
// to the current working directory when invoked via `go run`.
func AppDir() string {
	exe, err := os.Executable()
	if err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
			exe = resolved
		}
		if abs, err := filepath.Abs(exe); err == nil && abs != "" {
			exe = abs
		}
		dir := filepath.Dir(exe)
		tempDir := filepath.Clean(os.TempDir())
		cleanDir := filepath.Clean(dir)
		if !strings.HasPrefix(strings.ToLower(cleanDir), strings.ToLower(tempDir)) &&
			!strings.Contains(strings.ToLower(cleanDir), "go-build") {
			return dir
		}
	}
	wd, err := os.Getwd()
	if err == nil {
		return wd
	}
	return "."
}

// DefaultValorantServers returns the 3 ICMP-friendly European Valorant game server IPs.
func DefaultValorantServers() []ValorantServer {
	return []ValorantServer{
		{
			ID:      "stockholm",
			Name:    "Stockholm",
			Region:  "SE",
			Host:    "185.76.9.135",
			TCPPort: 0,
		},
		{
			ID:      "frankfurt",
			Name:    "Frankfurt",
			Region:  "DE",
			Host:    "185.102.219.93",
			TCPPort: 0,
		},
		{
			ID:      "warsaw",
			Name:    "Warsaw",
			Region:  "PL",
			Host:    "185.246.208.67",
			TCPPort: 0,
		},
	}
}

// DefaultConfig returns sensible portable defaults for Zapret Island.
func DefaultConfig(baseDir string) Config {
	if baseDir == "" {
		baseDir = AppDir()
	}
	return Config{
		ZapretDir:       baseDir,
		LastStrategy:    "",
		AutoStart:       false,
		AutostartMode:   AutostartOff,
		GameFilter:      "",
		CustomDomains:   []string{"https://www.youtube.com", "https://discord.com"},
		StunServers:     []string{"stun.cloudflare.com:3478", "stun.l.google.com:19302"},
		GeneralPingHost: "1.1.1.1",
		Services: []ServiceProbe{
			{
				ID:           "youtube",
				Name:         "YouTube",
				URLs:         []string{"https://www.youtube.com"},
				RequireTLS13: true,
				Core:         true,
			},
			{
				ID:           "youtube_media",
				Name:         "YouTube Media",
				URLs:         []string{"https://i.ytimg.com"},
				RequireTLS13: true,
			},
			{
				ID:   "google",
				Name: "Google",
				URLs: []string{"https://www.google.com"},
			},
			{
				ID:   "cloudflare",
				Name: "Cloudflare",
				URLs: []string{"https://www.cloudflare.com", "https://1.1.1.1"},
			},
			{
				ID:   "discord_web",
				Name: "Discord Web",
				URLs: []string{"https://discord.com/api/v10/gateway"},
				Core: true,
			},
			{
				ID:   "discord_media",
				Name: "Discord Media",
				URLs: []string{"https://cdn.discordapp.com"},
			},
			{
				ID:   "roblox_web",
				Name: "Roblox Web",
				URLs: []string{"https://www.roblox.com"},
			},
			{
				ID:   "roblox_cdn1",
				Name: "Roblox CDN (tr)",
				URLs: []string{"https://tr.rbxcdn.com"},
			},
			{
				ID:   "roblox_cdn2",
				Name: "Roblox CDN (t0)",
				URLs: []string{"https://t0.rbxcdn.com"},
			},
			{
				ID:   "roblox_api",
				Name: "Roblox API",
				URLs: []string{"https://thumbnails.roblox.com"},
			},
			{
				ID:   "riot_auth",
				Name: "Riot Auth",
				URLs: []string{"https://auth.riotgames.com"},
				Core: true,
			},
			{
				ID:   "github",
				Name: "GitHub",
				URLs: []string{"https://github.com"},
			},
			{
				ID:   "twitch",
				Name: "Twitch",
				URLs: []string{"https://www.twitch.tv"},
			},
			{
				ID:   "steam",
				Name: "Steam",
				URLs: []string{"https://store.steampowered.com"},
			},
			{
				ID:   "spotify_web",
				Name: "Spotify Web / API",
				URLs: []string{"https://open.spotify.com"},
			},
			{
				ID:   "spotify_covers",
				Name: "Spotify Covers (i.scdn.co)",
				URLs: []string{"https://i.scdn.co"},
			},
			{
				ID:   "spotify_playlist_cdn",
				Name: "Spotify Playlist CDN",
				URLs: []string{"https://mosaic.scdn.co", "https://image-cdn-fa.spotifycdn.com"},
			},
		},
		ValorantServers: DefaultValorantServers(),
		Theme: ThemeConfig{
			Mode:            "wallpaper",
			AccentHex:       "#38BDF8",
			GlassOpacity:    0.72,
			GlassTint:       0.14,
			GlassBlur:       28,
			GlassStyle:      "smooth",
			AnimSpeed:       1.0,
			HideFromTaskbar: false,
			Preset:          "ice-blue",
		},
	}
}

// Store manages thread-safe loading and atomic persistence of config.json.
type Store struct {
	mu      sync.RWMutex
	baseDir string
	cfg     Config
}

// NewStore creates a Store rooted at baseDir (or AppDir if empty).
func NewStore(baseDir string) *Store {
	if baseDir == "" {
		baseDir = AppDir()
	}
	return &Store{
		baseDir: baseDir,
		cfg:     DefaultConfig(baseDir),
	}
}

// BaseDir returns the resolved portable root directory.
func (s *Store) BaseDir() string {
	return s.baseDir
}

// ConfigPath returns the full path to config.json.
func (s *Store) ConfigPath() string {
	return filepath.Join(s.baseDir, "config.json")
}

// ResultsPath returns the full path to results.json.
func (s *Store) ResultsPath() string {
	return filepath.Join(s.baseDir, "results.json")
}

// Load reads config.json from disk, creating a default file if it does not exist.
func (s *Store) Load() (Config, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	defaults := DefaultConfig(s.baseDir)
	data, err := os.ReadFile(s.ConfigPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			s.cfg = defaults
			_ = s.writeLocked(defaults)
			return cloneConfig(defaults), nil
		}
		return cloneConfig(defaults), err
	}

	cfg := defaults
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cloneConfig(defaults), err
	}
	migrated := normalizeConfig(&cfg, defaults)
	if migrated {
		_ = s.writeLocked(cfg)
	}
	s.cfg = cfg
	return cloneConfig(cfg), nil
}

// Get returns a copy of the currently loaded configuration.
func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneConfig(s.cfg)
}

// Save validates, stores, and atomically writes cfg to config.json.
func (s *Store) Save(cfg Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	defaults := DefaultConfig(s.baseDir)
	normalizeConfig(&cfg, defaults)
	if err := s.writeLocked(cfg); err != nil {
		return err
	}
	s.cfg = cfg
	return nil
}

func (s *Store) writeLocked(cfg Config) error {
	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmpFile, err := os.CreateTemp(s.baseDir, "config.*.tmp")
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

	if _, err := tmpFile.Write(data); err != nil {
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

	if err := os.Rename(tmpPath, s.ConfigPath()); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func normalizeConfig(cfg *Config, defaults Config) bool {
	migrated := false
	if strings.TrimSpace(cfg.ZapretDir) == "" {
		cfg.ZapretDir = defaults.ZapretDir
	} else if !filepath.IsAbs(cfg.ZapretDir) && filepath.IsAbs(defaults.ZapretDir) {
		cfg.ZapretDir = filepath.Join(defaults.ZapretDir, cfg.ZapretDir)
	}
	if cfg.AutostartMode == "" && cfg.AutoStart {
		cfg.AutostartMode = AutostartLast
	}
	switch cfg.AutostartMode {
	case AutostartOff, AutostartLast, AutostartBest:
	default:
		cfg.AutostartMode = AutostartOff
	}
	cfg.AutoStart = cfg.AutostartMode != AutostartOff
	if needsValorantMigration(cfg.ValorantServers) {
		cfg.ValorantServers = DefaultValorantServers()
		migrated = true
	} else {
		for i := range cfg.ValorantServers {
			if cfg.ValorantServers[i].TCPPort < 0 {
				cfg.ValorantServers[i].TCPPort = 0
			}
		}
	}
	if len(cfg.Services) == 0 || isLegacyDefaultServices(cfg.Services) {
		cfg.Services = append([]ServiceProbe(nil), defaults.Services...)
	} else {
		ensureDefaultProbes(&cfg.Services, defaults.Services, []string{"spotify_web", "spotify_covers", "spotify_playlist_cdn"})
	}
	if cfg.CustomDomains == nil {
		cfg.CustomDomains = append([]string(nil), defaults.CustomDomains...)
	}
	if len(cfg.StunServers) == 0 {
		cfg.StunServers = append([]string(nil), defaults.StunServers...)
	}
	if strings.TrimSpace(cfg.GeneralPingHost) == "" {
		cfg.GeneralPingHost = defaults.GeneralPingHost
	}
	switch cfg.Theme.Mode {
	case "wallpaper", "windows", "manual":
	default:
		cfg.Theme.Mode = defaults.Theme.Mode
	}
	if strings.TrimSpace(cfg.Theme.AccentHex) == "" {
		cfg.Theme.AccentHex = defaults.Theme.AccentHex
	}
	if cfg.Theme.GlassOpacity <= 0 || cfg.Theme.GlassOpacity > 1 {
		cfg.Theme.GlassOpacity = defaults.Theme.GlassOpacity
	}
	if cfg.Theme.GlassTint < 0 || cfg.Theme.GlassTint > 1 {
		cfg.Theme.GlassTint = defaults.Theme.GlassTint
	}
	if cfg.Theme.GlassBlur < 0 || cfg.Theme.GlassBlur > 64 {
		cfg.Theme.GlassBlur = defaults.Theme.GlassBlur
	}
	cfg.Theme.GlassStyle = "smooth"
	if cfg.Theme.AnimSpeed < 0 || cfg.Theme.AnimSpeed > 2 {
		cfg.Theme.AnimSpeed = defaults.Theme.AnimSpeed
	}
	return migrated
}

func needsValorantMigration(servers []ValorantServer) bool {
	if len(servers) == 0 {
		return true
	}
	for _, s := range servers {
		id := strings.ToLower(strings.TrimSpace(s.ID))
		name := strings.ToLower(strings.TrimSpace(s.Name))
		region := strings.ToLower(strings.TrimSpace(s.Region))
		host := strings.ToLower(strings.TrimSpace(s.Host))
		note := strings.ToLower(strings.TrimSpace(s.Note))

		if strings.Contains(id, "london") || strings.Contains(name, "london") ||
			strings.Contains(id, "paris") || strings.Contains(name, "paris") ||
			region == "uk" || region == "gb" || region == "fr" {
			return true
		}
		if strings.Contains(host, "amazonaws.com") || strings.Contains(host, "onet.pl") {
			return true
		}
		if strings.HasPrefix(host, "162.249.") ||
			strings.HasPrefix(host, "185.40.") ||
			strings.HasPrefix(host, "192.207.") {
			return true
		}
		if strings.Contains(note, "riot direct") {
			return true
		}
	}
	return false
}

func ensureDefaultProbes(dst *[]ServiceProbe, defaults []ServiceProbe, ids []string) {
	present := make(map[string]bool, len(*dst))
	for _, s := range *dst {
		present[s.ID] = true
	}
	defMap := make(map[string]ServiceProbe, len(defaults))
	for _, s := range defaults {
		defMap[s.ID] = s
	}
	for _, id := range ids {
		if !present[id] {
			if def, ok := defMap[id]; ok {
				*dst = append(*dst, def)
			}
		}
	}
}

func isLegacyDefaultServices(services []ServiceProbe) bool {
	if len(services) != 7 {
		return false
	}
	for _, s := range services {
		if s.ID == "roblox" {
			return true
		}
	}
	return false
}

func cloneConfig(cfg Config) Config {
	out := cfg
	out.CustomDomains = append([]string(nil), cfg.CustomDomains...)
	out.StunServers = append([]string(nil), cfg.StunServers...)
	out.Services = make([]ServiceProbe, len(cfg.Services))
	for i, s := range cfg.Services {
		s.URLs = append([]string(nil), s.URLs...)
		out.Services[i] = s
	}
	out.ValorantServers = append([]ValorantServer(nil), cfg.ValorantServers...)
	return out
}
