package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Strategy represents a parsed zapret .bat strategy targeting winws.exe or winws2.exe.
type Strategy struct {
	Name        string   `json:"name"`
	FileName    string   `json:"file_name"`
	FilePath    string   `json:"file_path"`
	WinwsPath   string   `json:"winws_path"`
	BinaryName  string   `json:"binary_name"`
	WorkDir     string   `json:"work_dir"`
	Args        []string `json:"args"`
	RawCommand  string   `json:"raw_command"`
	FullCommand string   `json:"full_command"`
	Valid       bool     `json:"valid"`
	Error       string   `json:"error,omitempty"`
}

var (
	envVarPattern     = regexp.MustCompile(`%([A-Za-z0-9_~]+)%`)
	multiCommaPattern = regexp.MustCompile(`,{2,}`)
)

// ScanDir scans dir for .bat files that launch winws.exe, returning them sorted by filename.
func ScanDir(dir string, extraVars map[string]string) ([]Strategy, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("zapret directory is empty")
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil, err
	}

	strategies := make([]Strategy, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".bat") {
			continue
		}
		batPath := filepath.Join(absDir, entry.Name())
		st, err := ParseBatFile(batPath, extraVars)
		if err != nil || st == nil {
			// Ignore non-winws service/utility scripts.
			continue
		}
		strategies = append(strategies, *st)
	}

	sort.Slice(strategies, func(i, j int) bool {
		return strings.ToLower(strategies[i].FileName) < strings.ToLower(strategies[j].FileName)
	})
	return strategies, nil
}

// ParseBatFile parses a single .bat file and returns a Strategy if it invokes winws.exe.
// Returns (nil, nil) if the script does not launch winws.exe (e.g., service.bat, check_updates.bat).
func ParseBatFile(batPath string, extraVars map[string]string) (*Strategy, error) {
	absBat, err := filepath.Abs(batPath)
	if err != nil {
		return nil, err
	}
	rawBytes, err := os.ReadFile(absBat)
	if err != nil {
		return nil, err
	}

	content := string(rawBytes)
	content = strings.TrimPrefix(content, "\xEF\xBB\xBF")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")

	batDir := filepath.Dir(absBat)
	dp0 := batDir
	if !strings.HasSuffix(dp0, `\`) && !strings.HasSuffix(dp0, `/`) {
		dp0 += string(filepath.Separator)
	}

	fileName := filepath.Base(absBat)
	batName := strings.TrimSuffix(fileName, filepath.Ext(fileName))

	vars := make(map[string]string)
	vars["~dp0"] = dp0
	vars["~dp0."] = batDir
	vars["~n0"] = batName

	loadPackVariables(batDir, vars)

	for k, v := range extraVars {
		lk := strings.ToLower(strings.TrimSpace(k))
		if lk == "" {
			continue
		}
		if strings.TrimSpace(v) != "" {
			vars[lk] = v
			if lk == "gamefilter" {
				vars["gamefiltertcp"] = v
				vars["gamefilterudp"] = v
			}
		}
	}

	logicalLines := mergeCaretLines(strings.Split(content, "\n"))
	workDir := batDir

	for _, line := range logicalLines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || isCommentOrLabel(trimmed) {
			continue
		}
		trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "@"))
		if trimmed == "" || isCommentOrLabel(trimmed) {
			continue
		}

		lower := strings.ToLower(trimmed)

		// Track `cd /d <path>` or `cd <path>`
		if strings.HasPrefix(lower, "cd ") || strings.HasPrefix(lower, "cd\t") {
			if nextDir := parseCdDir(trimmed, workDir, vars); nextDir != "" {
				workDir = nextDir
			}
			continue
		}

		// Track `set VAR=VALUE` or `set "VAR=VALUE"`
		if strings.HasPrefix(lower, "set ") || strings.HasPrefix(lower, "set\t") {
			parseSetStmt(trimmed[3:], vars)
			continue
		}

		// Skip known non-launch shell/utility statements before command parsing.
		if isUtilityLine(lower) {
			continue
		}

		// Expand variables on candidate launch lines.
		expanded := expandVars(trimmed, vars)
		tokens := tokenizeCmdLine(expanded)
		if len(tokens) == 0 {
			continue
		}

		cmdWorkDir := workDir
		if strings.EqualFold(tokens[0], "start") {
			var rest []string
			var startDir string
			rest, startDir = stripStartPrefix(tokens[1:])
			if startDir != "" {
				cmdWorkDir = resolveDir(startDir, workDir)
			}
			tokens = rest
		}

		if len(tokens) == 0 {
			continue
		}

		exeTok := tokens[0]
		if !isWinwsBinary(exeTok) {
			continue
		}

		winwsPath := resolveWinwsPath(exeTok, cmdWorkDir, batDir)
		binName := filepath.Base(winwsPath)

		args := make([]string, 0, len(tokens)-1)
		for _, tok := range tokens[1:] {
			cleaned := sanitizeArg(tok)
			if cleaned != "" {
				args = append(args, cleaned)
			}
		}

		return &Strategy{
			Name:        batName,
			FileName:    fileName,
			FilePath:    absBat,
			WinwsPath:   winwsPath,
			BinaryName:  binName,
			WorkDir:     filepath.Clean(batDir),
			Args:        args,
			RawCommand:  expanded,
			FullCommand: BuildWindowsCommandLine(winwsPath, args),
			Valid:       true,
		}, nil
	}

	return nil, nil
}

func mergeCaretLines(lines []string) []string {
	out := make([]string, 0, len(lines))
	var cur strings.Builder
	continuing := false

	for _, raw := range lines {
		trimmedRight := strings.TrimRight(raw, " \t")
		trimmedBoth := strings.TrimSpace(trimmedRight)

		if trimmedBoth == "" || isCommentOrLabel(trimmedBoth) {
			// Real Zapret 2 .bat files separate rule blocks with blank lines after `^`.
			// Keep accumulating continuation lines across blank lines and comments.
			continue
		}

		if strings.HasSuffix(trimmedRight, "^") && !isCommentOrLabel(trimmedBoth) {
			part := strings.TrimSuffix(trimmedRight, "^")
			if continuing {
				part = strings.TrimLeft(part, " \t")
			}
			cur.WriteString(part)
			if !strings.HasSuffix(part, " ") && !strings.HasSuffix(part, "\t") {
				cur.WriteByte(' ')
			}
			continuing = true
			continue
		}

		if continuing {
			cur.WriteString(strings.TrimLeft(trimmedRight, " \t"))
			out = append(out, cur.String())
			cur.Reset()
			continuing = false
		} else {
			out = append(out, trimmedRight)
		}
	}

	if continuing && cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func isCommentOrLabel(trimmed string) bool {
	if trimmed == "" {
		return true
	}
	if strings.HasPrefix(trimmed, "::") || strings.HasPrefix(trimmed, ":") {
		return true
	}
	lower := strings.ToLower(trimmed)
	if lower == "rem" || strings.HasPrefix(lower, "rem ") || strings.HasPrefix(lower, "rem\t") {
		return true
	}
	if lower == "@rem" || strings.HasPrefix(lower, "@rem ") || strings.HasPrefix(lower, "@rem\t") {
		return true
	}
	return false
}

func isUtilityLine(lower string) bool {
	prefixes := []string{
		"sc ", "sc\t", "sc.exe ",
		"taskkill ", "taskkill.exe ",
		"tasklist ", "tasklist.exe ",
		"wmic ", "echo ", "echo.", "if ", "for ", "call ",
		"net ", "reg ", "findstr ", "del ", "copy ", "xcopy ",
		"mkdir ", "md ", "rmdir ", "timeout ", "pause", "exit",
		"chcp ", "cls", "title ", "color ", "pushd ", "popd",
		"goto ", "powershell ", "curl ", "certutil ",
	}
	for _, p := range prefixes {
		if strings.HasPrefix(lower, p) || lower == strings.TrimSpace(p) {
			return true
		}
	}
	return false
}

func parseCdDir(stmt, curWorkDir string, vars map[string]string) string {
	rest := strings.TrimSpace(stmt[2:])
	rest = expandVars(rest, vars)
	toks := tokenizeCmdLine(rest)
	if len(toks) == 0 {
		return ""
	}
	idx := 0
	if strings.EqualFold(toks[0], "/d") {
		idx = 1
	}
	if idx >= len(toks) {
		return ""
	}
	return resolveDir(toks[idx], curWorkDir)
}

func resolveDir(dir, base string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return base
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(base, dir)
	}
	return filepath.Clean(dir)
}

func parseSetStmt(rest string, vars map[string]string) {
	s := strings.TrimSpace(rest)
	if s == "" {
		return
	}
	lower := strings.ToLower(s)
	// Ignore interactive prompts (`set /p`) or bare `set` display.
	if strings.HasPrefix(lower, "/p ") || strings.HasPrefix(lower, "/p\t") || !strings.Contains(s, "=") {
		return
	}
	if strings.HasPrefix(lower, "/a ") || strings.HasPrefix(lower, "/a\t") {
		s = strings.TrimSpace(s[2:])
	}

	// Handle `set "VAR=VALUE"`
	if strings.HasPrefix(s, `"`) {
		if endQuote := strings.LastIndex(s, `"`); endQuote > 0 {
			s = s[1:endQuote]
		}
	}

	eqIdx := strings.IndexByte(s, '=')
	if eqIdx <= 0 {
		return
	}
	name := strings.TrimSpace(s[:eqIdx])
	val := s[eqIdx+1:]
	if name == "" {
		return
	}
	val = expandVars(val, vars)
	vars[strings.ToLower(name)] = val
}

func expandVars(input string, vars map[string]string) string {
	if !strings.Contains(input, "%") {
		return input
	}

	out := input
	// Support %~dp0. (path without trailing backslash) before %~dp0, and %~n0.
	if dp0Dot, ok := vars["~dp0."]; ok {
		out = replaceCaseInsensitive(out, "%~dp0.", dp0Dot)
	}
	if dp0, ok := vars["~dp0"]; ok {
		out = replaceCaseInsensitive(out, "%~dp0", dp0)
	}
	if n0, ok := vars["~n0"]; ok {
		out = replaceCaseInsensitive(out, "%~n0", n0)
	}

	// Expand up to 3 passes for nested variable definitions.
	for pass := 0; pass < 3; pass++ {
		changed := false
		out = envVarPattern.ReplaceAllStringFunc(out, func(match string) string {
			key := strings.ToLower(match[1 : len(match)-1])
			if val, ok := vars[key]; ok {
				changed = true
				return val
			}
			if envVal, ok := os.LookupEnv(match[1 : len(match)-1]); ok {
				changed = true
				return envVal
			}
			return match
		})
		if !changed {
			break
		}
	}
	return out
}

func replaceCaseInsensitive(s, old, newVal string) string {
	if old == "" {
		return s
	}
	lowerS := strings.ToLower(s)
	lowerOld := strings.ToLower(old)
	var b strings.Builder
	i := 0
	for {
		idx := strings.Index(lowerS[i:], lowerOld)
		if idx < 0 {
			b.WriteString(s[i:])
			break
		}
		b.WriteString(s[i : i+idx])
		b.WriteString(newVal)
		i += idx + len(old)
	}
	return b.String()
}

// tokenizeCmdLine splits a Windows command line into arguments while stripping
// surrounding or inline double quotes (e.g. --hostlist="C:\my dir\list.txt").
func tokenizeCmdLine(cmd string) []string {
	var tokens []string
	var cur strings.Builder
	inToken := false
	inQuotes := false

	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]
		switch {
		case ch == '"':
			inToken = true
			inQuotes = !inQuotes
		case (ch == ' ' || ch == '\t') && !inQuotes:
			if inToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				inToken = false
			}
		default:
			inToken = true
			cur.WriteByte(ch)
		}
	}
	if inToken {
		tokens = append(tokens, cur.String())
	}
	return tokens
}

// stripStartPrefix removes `start` switches and optional window title,
// returning remaining tokens and any `/d <dir>` working directory override.
func stripStartPrefix(tokens []string) ([]string, string) {
	var startDir string
	skippedTitle := false
	i := 0
	for i < len(tokens) {
		tok := tokens[i]
		lower := strings.ToLower(tok)
		switch {
		case lower == "/min" || lower == "/max" || lower == "/b" || lower == "/wait" ||
			lower == "/w" || lower == "/i" || lower == "/low" || lower == "/normal" ||
			lower == "/high" || lower == "/realtime" || lower == "/abovenormal" ||
			lower == "/belownormal" || lower == "/separate" || lower == "/shared":
			i++
		case lower == "/d":
			if i+1 < len(tokens) {
				startDir = tokens[i+1]
				i += 2
			} else {
				i++
			}
		case strings.HasPrefix(lower, "/d") && len(tok) > 2:
			startDir = tok[2:]
			i++
		case lower == "/node" || lower == "/affinity":
			if i+1 < len(tokens) {
				i += 2
			} else {
				i++
			}
		case strings.HasPrefix(lower, "/"):
			i++
		default:
			if isWinwsBinary(tok) {
				return tokens[i:], startDir
			}
			// `start` allows at most one optional window title before/between switches and executable.
			if !skippedTitle && i+1 < len(tokens) {
				skippedTitle = true
				i++
				continue
			}
			return tokens[i:], startDir
		}
	}
	return nil, startDir
}

func isWinwsBinary(tok string) bool {
	base := strings.ToLower(filepath.Base(tok))
	return base == "winws.exe" || base == "winws" || base == "winws2.exe" || base == "winws2"
}

func resolveWinwsPath(exeTok, cmdWorkDir, batDir string) string {
	if filepath.IsAbs(exeTok) {
		return filepath.Clean(exeTok)
	}
	candidates := []string{
		filepath.Clean(filepath.Join(cmdWorkDir, exeTok)),
		filepath.Clean(filepath.Join(batDir, exeTok)),
		filepath.Clean(filepath.Join(batDir, "bin", filepath.Base(exeTok))),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return candidates[0]
}

func sanitizeArg(arg string) string {
	// If an unknown %VAR% remained unexpanded inside a comma-separated list, strip it cleanly.
	if strings.Contains(arg, "%") {
		arg = envVarPattern.ReplaceAllString(arg, "")
		arg = multiCommaPattern.ReplaceAllString(arg, ",")
		arg = strings.TrimRight(arg, ",")
	}
	return strings.TrimSpace(arg)
}

func loadPackVariables(batDir string, vars map[string]string) {
	gfTCP, gfUDP := "12", "12"
	gfPath := filepath.Join(batDir, "utils", "game_filter.enabled")
	if raw, err := os.ReadFile(gfPath); err == nil {
		mode := "all"
		tcpRange := "1024-65535"
		udpRange := "1024-65535"
		for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			lower := strings.ToLower(trimmed)
			switch {
			case lower == "all" || lower == "mode=all":
				mode = "all"
			case lower == "tcp" || lower == "mode=tcp":
				mode = "tcp"
			case lower == "udp" || lower == "mode=udp":
				mode = "udp"
			case lower == "disabled" || lower == "mode=disabled":
				mode = "disabled"
			case strings.HasPrefix(lower, "tcp="):
				if v := strings.TrimSpace(trimmed[4:]); v != "" {
					tcpRange = v
					if mode == "disabled" {
						mode = "tcp"
					}
				}
			case strings.HasPrefix(lower, "udp="):
				if v := strings.TrimSpace(trimmed[4:]); v != "" {
					udpRange = v
					if mode == "disabled" {
						mode = "udp"
					}
				}
			}
		}
		switch mode {
		case "all":
			gfTCP, gfUDP = tcpRange, udpRange
		case "tcp":
			gfTCP, gfUDP = tcpRange, "12"
		case "udp":
			gfTCP, gfUDP = "12", udpRange
		}
	}
	vars["gamefilter"] = gfTCP
	vars["gamefiltertcp"] = gfTCP
	vars["gamefilterudp"] = gfUDP

	// Resolve Zapret 2 YoutubeWS options/profile from utils/youtube_ws.enabled + lua/*.lua
	ytOpts, ytProf := "", ""
	ytPath := filepath.Join(batDir, "utils", "youtube_ws.enabled")
	if raw, err := os.ReadFile(ytPath); err == nil {
		ytMode := ""
		for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
			lower := strings.ToLower(strings.TrimSpace(line))
			if strings.HasPrefix(lower, "mode=") {
				ytMode = strings.TrimSpace(lower[5:])
			}
		}
		luaComp := filepath.Join(batDir, "lua", "wssize-compensate.lua")
		luaRetry := filepath.Join(batDir, "lua", "wssize-retry.lua")
		if ytMode != "" && ytMode != "disabled" {
			baseOpts := fmt.Sprintf(`--wf-tcp-empty=1 --ipcache-hostname=1 --lua-init=@"%s" --lua-init=@"%s"`, luaComp, luaRetry)
			var actions string
			switch ytMode {
			case "ws-fake":
				ytOpts = baseOpts + " --blob=gz:0x00000000"
				actions = "--lua-desync=fake:blob=gz:tcp_seq=-10000:tcp_ack=-66000:ip_id=zero:repeats=5 --lua-desync=multidisorder:pos=1,midsld:ip_id=zero"
			case "ws-disorder":
				ytOpts = baseOpts
				actions = "--lua-desync=multidisorder:pos=1,midsld-1:ip_id=zero"
			case "ws-disorder2":
				ytOpts = baseOpts
				actions = "--lua-desync=multidisorder:pos=1,sld+2,midsld+2,endhost-3:ip_id=zero"
			}
			if actions != "" {
				ytProf = "--name=GooglevideoWS --filter-tcp=443 --hostlist-domains=googlevideo.com --payload=all --in-range=-s1 --lua-desync=wssize_first_retry --lua-desync=wssize_compensate --in-range=x --lua-desync=wssize:wsize=1:scale=1 --payload=tls_client_hello " + actions + " --new"
			}
		}
	}
	vars["youtubewsoptions"] = ytOpts
	vars["youtubewsprofile"] = ytProf
}

// BuildWindowsCommandLine formats an executable path and arguments for Windows CreateProcess.
func BuildWindowsCommandLine(exePath string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, escapeWindowsArg(exePath))
	for _, a := range args {
		parts = append(parts, escapeWindowsArg(a))
	}
	return strings.Join(parts, " ")
}

func escapeWindowsArg(s string) string {
	if s == "" {
		return `""`
	}
	needsQuotes := false
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' || s[i] == '"' {
			needsQuotes = true
			break
		}
	}
	if !needsQuotes {
		return s
	}

	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			slashes++
		case '"':
			for j := 0; j < slashes*2+1; j++ {
				b.WriteByte('\\')
			}
			slashes = 0
			b.WriteByte('"')
		default:
			for j := 0; j < slashes; j++ {
				b.WriteByte('\\')
			}
			slashes = 0
			b.WriteByte(s[i])
		}
	}
	for j := 0; j < slashes*2; j++ {
		b.WriteByte('\\')
	}
	b.WriteByte('"')
	return b.String()
}
