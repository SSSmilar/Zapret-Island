package runner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseBatFile_StandardFlowseal(t *testing.T) {
	dir := t.TempDir()
	batPath := filepath.Join(dir, "general (ALT).bat")
	batContent := "\xEF\xBB\xBF@echo off\r\n" +
		"chcp 65001 > nul\r\n" +
		":: Zapret strategy comment\r\n" +
		"set \"BIN=%~dp0bin\\\"\r\n" +
		"set \"LISTS=%~dp0lists\\\"\r\n" +
		"start \"zapret: general\" /min \"%BIN%winws.exe\" ^\r\n" +
		"--wf-tcp=80,443,%GameFilter% --wf-udp=443,50000-50100,%GameFilter% ^\r\n" +
		"--filter-tcp=80 --hostlist=\"%LISTS%list-general.txt\" --dpi-desync=fake,split2 --new ^\r\n" +
		"--filter-udp=443 --hostlist=\"%LISTS%list-general.txt\" --dpi-desync=fake --dpi-desync-repeats=6\r\n"

	if err := os.WriteFile(batPath, []byte(batContent), 0o644); err != nil {
		t.Fatalf("write bat: %v", err)
	}

	st, err := ParseBatFile(batPath, nil)
	if err != nil {
		t.Fatalf("ParseBatFile error: %v", err)
	}
	if st == nil {
		t.Fatalf("expected non-nil strategy")
	}
	if st.Name != "general (ALT)" || st.FileName != "general (ALT).bat" {
		t.Fatalf("unexpected names: %+v", st)
	}
	wantWinws := filepath.Join(dir, "bin", "winws.exe")
	if !strings.EqualFold(st.WinwsPath, wantWinws) {
		t.Fatalf("WinwsPath = %q, want %q", st.WinwsPath, wantWinws)
	}

	joined := strings.Join(st.Args, " ")
	if !strings.Contains(joined, "--wf-tcp=80,443,12") {
		t.Fatalf("expected default GameFilter=12 in args, got: %v", st.Args)
	}
	wantHostlist := "--hostlist=" + filepath.Join(dir, "lists", "list-general.txt")
	if !strings.Contains(joined, wantHostlist) {
		t.Fatalf("expected %q in args, got: %v", wantHostlist, st.Args)
	}
}

func TestParseBatFile_GameFilterEnabledFile(t *testing.T) {
	dir := t.TempDir()
	utilsDir := filepath.Join(dir, "utils")
	if err := os.MkdirAll(utilsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(utilsDir, "game_filter.enabled"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}

	batPath := filepath.Join(dir, "general.bat")
	batContent := "set BIN=%~dp0bin\\\r\n\"%BIN%winws.exe\" --wf-tcp=80,443,%GameFilter%\r\n"
	if err := os.WriteFile(batPath, []byte(batContent), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := ParseBatFile(batPath, nil)
	if err != nil || st == nil {
		t.Fatalf("unexpected parse failure: st=%v err=%v", st, err)
	}
	if len(st.Args) != 1 || st.Args[0] != "--wf-tcp=80,443,1024-65535" {
		t.Fatalf("unexpected args: %v", st.Args)
	}
}

func TestParseBatFile_SpacesInDirectory(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "My Zapret Pack v2")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	batPath := filepath.Join(dir, "discord.bat")
	batContent := "set \"BIN=%~dp0bin\\\"\r\n" +
		"start \"zapret\" /B /D \"%~dp0bin\" \"%BIN%winws.exe\" --wf-udp=443 --hostlist=\"%~dp0lists\\list-discord.txt\"\r\n"
	if err := os.WriteFile(batPath, []byte(batContent), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := ParseBatFile(batPath, nil)
	if err != nil || st == nil {
		t.Fatalf("ParseBatFile failed: st=%v err=%v", st, err)
	}
	wantWinws := filepath.Join(dir, "bin", "winws.exe")
	if st.WinwsPath != wantWinws {
		t.Fatalf("WinwsPath = %q, want %q", st.WinwsPath, wantWinws)
	}
	wantWorkDir := filepath.Clean(dir)
	if st.WorkDir != wantWorkDir {
		t.Fatalf("WorkDir = %q, want %q", st.WorkDir, wantWorkDir)
	}
	wantArg := "--hostlist=" + filepath.Join(dir, "lists", "list-discord.txt")
	if len(st.Args) < 2 || st.Args[1] != wantArg {
		t.Fatalf("Args = %v, want %q at index 1", st.Args, wantArg)
	}
}

func TestScanDir_FiltersServiceAndUtilityScripts(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"service.bat": "@echo off\r\n" +
			"sc create zapret binPath= \"\\\"%~dp0bin\\winws.exe\\\" --wf-tcp=80\"\r\n" +
			"taskkill /IM winws.exe /F\r\n",
		"check_updates.bat": "@echo off\r\n" +
			"curl -s https://example.com/version.txt\r\n" +
			"pause\r\n",
		"strategy_b.bat": "set \"BIN=%~dp0bin\\\"\r\n\"%BIN%winws.exe\" --wf-tcp=443\r\n",
		"strategy_a.bat": "set \"BIN=%~dp0bin\\\"\r\nstart \"zapret\" /min \"%BIN%winws.exe\" --wf-udp=443\r\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	list, err := ScanDir(dir, nil)
	if err != nil {
		t.Fatalf("ScanDir error: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 strategies, got %d: %+v", len(list), list)
	}
	if list[0].FileName != "strategy_a.bat" || list[1].FileName != "strategy_b.bat" {
		t.Fatalf("unexpected sorted order: %+v", list)
	}
}

func TestParseBatFile_Zapret2Winws2AndLua(t *testing.T) {
	dir := t.TempDir()
	binDir := filepath.Join(dir, "bin")
	luaDir := filepath.Join(dir, "lua")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(luaDir, 0o755); err != nil {
		t.Fatal(err)
	}
	winws2Exe := filepath.Join(binDir, "winws2.exe")
	if err := os.WriteFile(winws2Exe, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}

	batPath := filepath.Join(dir, "zapret2.bat")
	batContent := "@echo off\r\n" +
		"set \"BIN=%~dp0bin\\\"\r\n" +
		"start \"zapret2\" /min \"%BIN%winws2.exe\" ^\r\n" +
		"--wf-tcp-out=80,443 ^\r\n" +
		"--lua-init=@lua/zapret-lib.lua --lua-init=@lua/zapret-antidpi.lua ^\r\n" +
		"--hostlist=lists/list-general.txt\r\n"
	if err := os.WriteFile(batPath, []byte(batContent), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := ParseBatFile(batPath, nil)
	if err != nil || st == nil {
		t.Fatalf("ParseBatFile(winws2) failed: st=%v err=%v", st, err)
	}
	if !strings.EqualFold(st.BinaryName, "winws2.exe") {
		t.Fatalf("BinaryName = %q, want winws2.exe", st.BinaryName)
	}
	if !strings.EqualFold(st.WinwsPath, winws2Exe) {
		t.Fatalf("WinwsPath = %q, want %q", st.WinwsPath, winws2Exe)
	}
	if st.WorkDir != filepath.Clean(dir) {
		t.Fatalf("WorkDir = %q, want zapretDir %q", st.WorkDir, filepath.Clean(dir))
	}
	joined := strings.Join(st.Args, " ")
	if !strings.Contains(joined, "--lua-init=@lua/zapret-lib.lua") {
		t.Fatalf("expected lua arg preserved, got: %v", st.Args)
	}
}

func TestParseBatFile_Zapret2BlankLinesAfterCaret(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"bin", "lua", "lists", "utils"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	winws2Exe := filepath.Join(dir, "bin", "winws2.exe")
	if err := os.WriteFile(winws2Exe, []byte{}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "utils", "game_filter.enabled"), []byte("all\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "utils", "youtube_ws.enabled"), []byte("mode=ws-disorder\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	batPath := filepath.Join(dir, "general (ALT9).bat")
	batContent := "@echo off\r\n" +
		"cd /d \"%~dp0\"\r\n" +
		"set \"BIN=%~dp0bin\\\"\r\n" +
		"set \"LISTS=%~dp0lists\\\"\r\n" +
		"set \"LUA=%~dp0lua\\\"\r\n" +
		"cd /d %BIN%\r\n" +
		"start \"zapret: %~n0\" /min \"%BIN%winws2.exe\" --wf-tcp-out=80,443,%GameFilterTCP% --wf-udp-out=443,%GameFilterUDP% %YoutubeWSOptions% ^\r\n" +
		"\r\n" +
		"--blob=zero4:0x00000000 ^\r\n" +
		"\r\n" +
		"--lua-init=@\"%LUA%blobs.lua\" ^\r\n" +
		"\r\n" +
		"%YoutubeWSProfile% ^\r\n" +
		"--name=\"Domain Quic\" ^\r\n" +
		"--filter-udp=443 ^\r\n" +
		"--hostlist=\"%LISTS%list-general.txt\" --hostlist=\"%LISTS%list-general-user.txt\" ^\r\n" +
		"\r\n" +
		"--name=\"IP TLS\" ^\r\n" +
		"--filter-tcp=80,443 ^\r\n" +
		"--ipset=\"%LISTS%ipset-all.txt\"\r\n"

	if err := os.WriteFile(batPath, []byte(batContent), 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := ParseBatFile(batPath, nil)
	if err != nil || st == nil {
		t.Fatalf("ParseBatFile failed: st=%v err=%v", st, err)
	}

	joined := strings.Join(st.Args, " ")
	mustHave := []string{
		"--wf-tcp-out=80,443,1024-65535",
		"--wf-udp-out=443,1024-65535",
		"--blob=zero4:0x00000000",
		"--lua-init=@" + filepath.Join(dir, "lua", "blobs.lua"),
		"--name=GooglevideoWS",
		"--filter-udp=443",
		"--hostlist=" + filepath.Join(dir, "lists", "list-general.txt"),
		"--hostlist=" + filepath.Join(dir, "lists", "list-general-user.txt"),
		"--ipset=" + filepath.Join(dir, "lists", "ipset-all.txt"),
	}
	for _, m := range mustHave {
		if !strings.Contains(joined, m) {
			t.Fatalf("missing expected arg %q in parsed args: %v", m, st.Args)
		}
	}
	if !strings.Contains(st.FullCommand, "winws2.exe") || !strings.Contains(st.FullCommand, "--filter-udp=443") {
		t.Fatalf("unexpected FullCommand: %s", st.FullCommand)
	}
}
