package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetSpotifyFix_AddAndCleanRemove(t *testing.T) {
	dir := t.TempDir()
	listDir := filepath.Join(dir, "lists")
	if err := os.MkdirAll(listDir, 0o755); err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(listDir, "list-general.txt")
	original := "youtube.com\r\ndiscord.com\r\n"
	legacy := original + LegacyRobloxStartMarker + "\r\nroblox.com\r\n" + LegacyRobloxEndMarker + "\r\n"
	if err := os.WriteFile(listPath, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SetSpotifyFix(dir, true); err != nil {
		t.Fatalf("SetSpotifyFix(true): %v", err)
	}
	// Calling twice must be idempotent
	if err := SetSpotifyFix(dir, true); err != nil {
		t.Fatalf("SetSpotifyFix(true) 2nd: %v", err)
	}

	st := GetTweaksStatus(dir)
	if !st.SpotifyFix {
		t.Fatalf("expected SpotifyFix=true")
	}

	raw, _ := os.ReadFile(listPath)
	text := string(raw)
	if strings.Contains(text, LegacyRobloxStartMarker) {
		t.Fatalf("expected legacy Roblox marker cleaned up, got:\n%s", text)
	}
	if strings.Count(text, SpotifyFixStartMarker) != 1 {
		t.Fatalf("expected exactly 1 start marker, got:\n%s", text)
	}
	for _, dom := range []string{
		"open.spotify.com",
		"i.scdn.co",
		"mosaic.scdn.co",
		"image-cdn-fa.spotifycdn.com",
		"wrapped-images.spotifycdn.com",
	} {
		if !strings.Contains(text, dom) {
			t.Fatalf("missing domain %s:\n%s", dom, text)
		}
	}

	if err := SetSpotifyFix(dir, false); err != nil {
		t.Fatalf("SetSpotifyFix(false): %v", err)
	}
	if GetTweaksStatus(dir).SpotifyFix {
		t.Fatalf("expected SpotifyFix=false after removal")
	}
	afterRaw, _ := os.ReadFile(listPath)
	if string(afterRaw) != original {
		t.Fatalf("after removal = %q, want original %q", string(afterRaw), original)
	}
}

func TestSetSpotifyFix_PrefersUserListWhenReferencedByBat(t *testing.T) {
	dir := t.TempDir()
	listDir := filepath.Join(dir, "lists")
	if err := os.MkdirAll(listDir, 0o755); err != nil {
		t.Fatal(err)
	}
	userList := filepath.Join(listDir, "list-general-user.txt")
	if err := os.WriteFile(userList, []byte("domain.example.abc\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bat := filepath.Join(dir, "general.bat")
	if err := os.WriteFile(bat, []byte("\"%~dp0bin\\winws2.exe\" --hostlist=\"%~dp0lists\\list-general.txt\" --hostlist=\"%~dp0lists\\list-general-user.txt\"\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SetSpotifyFix(dir, true); err != nil {
		t.Fatalf("SetSpotifyFix(true): %v", err)
	}
	st := GetTweaksStatus(dir)
	if !st.SpotifyFix || !strings.EqualFold(st.ListPath, userList) {
		t.Fatalf("expected userList %q targeted, got %+v", userList, st)
	}
	raw, _ := os.ReadFile(userList)
	if !strings.Contains(string(raw), "i.scdn.co") {
		t.Fatalf("expected spotify block in list-general-user.txt, got:\n%s", string(raw))
	}
}

func TestCleanupLegacyRobloxFix_Startup(t *testing.T) {
	dir := t.TempDir()
	listDir := filepath.Join(dir, "lists")
	if err := os.MkdirAll(listDir, 0o755); err != nil {
		t.Fatal(err)
	}
	listPath := filepath.Join(listDir, "list-general.txt")
	orig := "youtube.com\r\n"
	withLegacy := orig + LegacyRobloxStartMarker + "\r\nroblox.com\r\nt0.rbxcdn.com\r\n" + LegacyRobloxEndMarker + "\r\n"
	if err := os.WriteFile(listPath, []byte(withLegacy), 0o644); err != nil {
		t.Fatal(err)
	}

	CleanupLegacyRobloxFix(dir)

	after, _ := os.ReadFile(listPath)
	if string(after) != orig {
		t.Fatalf("got %q, want %q", string(after), orig)
	}
}

func TestSetGameFilter_ToggleAndParse(t *testing.T) {
	dir := t.TempDir()
	batPath := filepath.Join(dir, "general.bat")
	if err := os.WriteFile(batPath, []byte("\"%~dp0bin\\winws.exe\" --wf-tcp=80,443,%GameFilter%\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := SetGameFilter(dir, true); err != nil {
		t.Fatalf("SetGameFilter(true): %v", err)
	}
	if !GetTweaksStatus(dir).GameFilter {
		t.Fatalf("expected GameFilter=true")
	}
	st, err := ParseBatFile(batPath, nil)
	if err != nil || st == nil || st.Args[0] != "--wf-tcp=80,443,1024-65535" {
		t.Fatalf("unexpected parsed strategy with game filter on: %+v err=%v", st, err)
	}

	if err := SetGameFilter(dir, false); err != nil {
		t.Fatalf("SetGameFilter(false): %v", err)
	}
	if GetTweaksStatus(dir).GameFilter {
		t.Fatalf("expected GameFilter=false")
	}
	st, err = ParseBatFile(batPath, nil)
	if err != nil || st == nil || st.Args[0] != "--wf-tcp=80,443,12" {
		t.Fatalf("unexpected parsed strategy with game filter off: %+v err=%v", st, err)
	}
}
