package runner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const (
	SpotifyFixStartMarker   = "# --- ZAPRET-ISLAND SPOTIFY FIX START ---"
	SpotifyFixEndMarker     = "# --- ZAPRET-ISLAND SPOTIFY FIX END ---"
	LegacyRobloxStartMarker = "# --- ZAPRET-ISLAND ROBLOX FIX START ---"
	LegacyRobloxEndMarker   = "# --- ZAPRET-ISLAND ROBLOX FIX END ---"
)

var spotifyFixDomains = []string{
	"spotify.com",
	"open.spotify.com",
	"api.spotify.com",
	"spclient.wg.spotify.com",
	"apresolve.spotify.com",
	"scdn.co",
	"i.scdn.co",
	"mosaic.scdn.co",
	"t.scdn.co",
	"lineup-images.scdn.co",
	"newjams-images.scdn.co",
	"daily-mix.scdn.co",
	"charts-images.scdn.co",
	"spotifycdn.com",
	"image-cdn-fa.spotifycdn.com",
	"image-cdn-ak.spotifycdn.com",
	"pickasso.spotifycdn.com",
	"blend-playlist-covers.spotifycdn.com",
	"seed-mix-image.spotifycdn.com",
	"wrapped-images.spotifycdn.com",
}

// TweaksStatus reports the state of Zapret quick tweaks in zapretDir.
type TweaksStatus struct {
	SpotifyFix bool   `json:"spotify_fix"`
	GameFilter bool   `json:"game_filter"`
	ListPath   string `json:"list_path"`
	FilterPath string `json:"filter_path"`
}

// ResolveHostlistPath inspects the .bat strategies in zapretDir to determine which hostlist
// file receives custom domain blocks. If .bat strategies include `list-general-user.txt`,
// it targets `lists/list-general-user.txt`; otherwise `lists/list-general.txt`.
func ResolveHostlistPath(zapretDir string) string {
	userList := filepath.Join(zapretDir, "lists", "list-general-user.txt")
	generalList := filepath.Join(zapretDir, "lists", "list-general.txt")

	strategies, err := ScanDir(zapretDir, nil)
	if err == nil {
		for _, st := range strategies {
			for _, arg := range st.Args {
				lower := strings.ToLower(arg)
				if strings.HasPrefix(lower, "--hostlist=") && strings.Contains(lower, "list-general-user.txt") {
					return userList
				}
			}
		}
	}
	return generalList
}

// CleanupLegacyRobloxFix removes any leftover ZAPRET-ISLAND ROBLOX FIX marked block
// from both lists/list-general-user.txt and lists/list-general.txt without touching other lines.
func CleanupLegacyRobloxFix(zapretDir string) {
	if strings.TrimSpace(zapretDir) == "" {
		return
	}
	_ = removeBlockFromFile(filepath.Join(zapretDir, "lists", "list-general-user.txt"), LegacyRobloxStartMarker, LegacyRobloxEndMarker)
	_ = removeBlockFromFile(filepath.Join(zapretDir, "lists", "list-general.txt"), LegacyRobloxStartMarker, LegacyRobloxEndMarker)
}

// GetTweaksStatus inspects the resolved hostlist file and utils/game_filter.enabled inside zapretDir.
func GetTweaksStatus(zapretDir string) TweaksStatus {
	targetList := ResolveHostlistPath(zapretDir)
	altList := filepath.Join(zapretDir, "lists", "list-general.txt")
	if strings.EqualFold(targetList, altList) {
		altList = filepath.Join(zapretDir, "lists", "list-general-user.txt")
	}
	filterPath := filepath.Join(zapretDir, "utils", "game_filter.enabled")

	st := TweaksStatus{
		ListPath:   targetList,
		FilterPath: filterPath,
	}

	if hasMarkedBlock(targetList, SpotifyFixStartMarker, SpotifyFixEndMarker) ||
		hasMarkedBlock(altList, SpotifyFixStartMarker, SpotifyFixEndMarker) {
		st.SpotifyFix = true
	}

	if raw, err := os.ReadFile(filterPath); err == nil {
		txt := strings.ToLower(strings.TrimSpace(string(raw)))
		if txt != "disabled" && txt != "mode=disabled" {
			st.GameFilter = true
		}
	}
	return st
}

// SetSpotifyFix adds or cleanly removes the marked Spotify & cover CDN block in the active hostlist
// (list-general-user.txt when used by .bat strategies, otherwise list-general.txt),
// also cleaning up any leftover legacy Roblox fix block.
func SetSpotifyFix(zapretDir string, enable bool) error {
	if strings.TrimSpace(zapretDir) == "" {
		return errors.New("zapret directory is empty")
	}

	CleanupLegacyRobloxFix(zapretDir)

	targetList := ResolveHostlistPath(zapretDir)
	userList := filepath.Join(zapretDir, "lists", "list-general-user.txt")
	generalList := filepath.Join(zapretDir, "lists", "list-general.txt")

	if !enable {
		if err := removeBlockFromFile(userList, SpotifyFixStartMarker, SpotifyFixEndMarker); err != nil {
			return err
		}
		return removeBlockFromFile(generalList, SpotifyFixStartMarker, SpotifyFixEndMarker)
	}

	// Remove any stale copy from the alternate file before writing to targetList.
	if strings.EqualFold(targetList, userList) {
		_ = removeBlockFromFile(generalList, SpotifyFixStartMarker, SpotifyFixEndMarker)
	} else {
		_ = removeBlockFromFile(userList, SpotifyFixStartMarker, SpotifyFixEndMarker)
	}

	return upsertBlockInFile(targetList, SpotifyFixStartMarker, SpotifyFixEndMarker, spotifyFixDomains)
}

func hasMarkedBlock(path, startMarker, endMarker string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	txt := string(data)
	return strings.Contains(txt, startMarker) && strings.Contains(txt, endMarker)
}

func removeBlockFromFile(listPath, startMarker, endMarker string) error {
	rawBytes, err := os.ReadFile(listPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	content := string(rawBytes)
	if !strings.Contains(content, startMarker) {
		return nil
	}
	eol := "\r\n"
	if !strings.Contains(content, "\r\n") {
		eol = "\n"
	}
	cleaned := stripMarkedBlock(content, startMarker, endMarker)
	out := strings.ReplaceAll(cleaned, "\n", eol)
	return os.WriteFile(listPath, []byte(out), 0o644)
}

func upsertBlockInFile(listPath, startMarker, endMarker string, domains []string) error {
	rawBytes, err := os.ReadFile(listPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	eol := "\r\n"
	content := string(rawBytes)
	if content != "" && !strings.Contains(content, "\r\n") {
		eol = "\n"
	}

	cleaned := stripMarkedBlock(content, startMarker, endMarker)

	if err := os.MkdirAll(filepath.Dir(listPath), 0o755); err != nil {
		return err
	}

	blockLines := make([]string, 0, len(domains)+2)
	blockLines = append(blockLines, startMarker)
	blockLines = append(blockLines, domains...)
	blockLines = append(blockLines, endMarker)
	block := strings.Join(blockLines, "\n")

	var combined string
	if strings.TrimSpace(cleaned) == "" {
		combined = block + "\n"
	} else {
		trimmed := strings.TrimRight(cleaned, "\n")
		combined = trimmed + "\n" + block + "\n"
	}

	out := strings.ReplaceAll(combined, "\n", eol)
	return os.WriteFile(listPath, []byte(out), 0o644)
}

// SetGameFilter creates or removes utils/game_filter.enabled inside zapretDir.
func SetGameFilter(zapretDir string, enable bool) error {
	if strings.TrimSpace(zapretDir) == "" {
		return errors.New("zapret directory is empty")
	}
	filterPath := filepath.Join(zapretDir, "utils", "game_filter.enabled")
	if enable {
		if err := os.MkdirAll(filepath.Dir(filterPath), 0o755); err != nil {
			return err
		}
		return os.WriteFile(filterPath, []byte("all\r\n"), 0o644)
	}
	if err := os.Remove(filterPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func stripMarkedBlock(content, startMarker, endMarker string) string {
	if content == "" {
		return ""
	}
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")
	kept := make([]string, 0, len(lines))
	inBlock := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == startMarker {
			inBlock = true
			continue
		}
		if trimmed == endMarker {
			inBlock = false
			continue
		}
		if !inBlock {
			kept = append(kept, line)
		}
	}
	result := strings.Join(kept, "\n")
	if strings.TrimSpace(result) == "" {
		return ""
	}
	if !strings.HasSuffix(result, "\n") {
		result += "\n"
	}
	return result
}
