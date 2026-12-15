//go:build windows

package autostart

import (
	"encoding/binary"
	"encoding/xml"
	"strings"
	"testing"
	"unicode/utf16"
)

func decodeUTF16LEWithBOM(t *testing.T, data []byte) string {
	t.Helper()
	if len(data) < 2 || data[0] != 0xFF || data[1] != 0xFE {
		t.Fatalf("expected UTF-16LE BOM (0xFF 0xFE), got %v", data[:min(len(data), 4)])
	}
	payload := data[2:]
	if len(payload)%2 != 0 {
		t.Fatalf("UTF-16LE payload length %d is odd", len(payload))
	}
	u16 := make([]uint16, len(payload)/2)
	for i := range u16 {
		u16[i] = binary.LittleEndian.Uint16(payload[i*2 : i*2+2])
	}
	return string(utf16.Decode(u16))
}

func TestBuildTaskXML(t *testing.T) {
	exePath := `C:\Папка Zapret & Co\zapret-island.exe`
	workDir := `C:\Папка Zapret & Co`
	userID := `DESKTOP-PC\Пользователь`

	raw, err := BuildTaskXML(userID, exePath, workDir)
	if err != nil {
		t.Fatalf("BuildTaskXML error: %v", err)
	}

	text := decodeUTF16LEWithBOM(t, raw)

	// Verify required Task Scheduler tags and values.
	requiredFragments := []string{
		`<?xml version="1.0" encoding="UTF-16"?>`,
		`<LogonTrigger>`,
		`<UserId>DESKTOP-PC\Пользователь</UserId>`,
		`<RunLevel>HighestAvailable</RunLevel>`,
		`<DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>`,
		`<StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>`,
		`<ExecutionTimeLimit>PT0S</ExecutionTimeLimit>`,
		`<Command>C:\Папка Zapret &amp; Co\zapret-island.exe</Command>`,
		`<Arguments>--autostart</Arguments>`,
		`<WorkingDirectory>C:\Папка Zapret &amp; Co</WorkingDirectory>`,
	}
	for _, frag := range requiredFragments {
		if !strings.Contains(text, frag) {
			t.Fatalf("generated XML missing %q\nXML:\n%s", frag, text)
		}
	}

	// Ensure valid XML syntax after decoding to UTF-8.
	utf8XML := strings.Replace(text, `encoding="UTF-16"`, `encoding="UTF-8"`, 1)
	var parsed struct {
		XMLName xml.Name `xml:"Task"`
		Actions struct {
			Exec struct {
				Command          string `xml:"Command"`
				Arguments        string `xml:"Arguments"`
				WorkingDirectory string `xml:"WorkingDirectory"`
			} `xml:"Exec"`
		} `xml:"Actions"`
		Settings struct {
			DisallowStartIfOnBatteries bool   `xml:"DisallowStartIfOnBatteries"`
			StopIfGoingOnBatteries     bool   `xml:"StopIfGoingOnBatteries"`
			ExecutionTimeLimit         string `xml:"ExecutionTimeLimit"`
		} `xml:"Settings"`
	}
	if err := xml.Unmarshal([]byte(utf8XML), &parsed); err != nil {
		t.Fatalf("XML unmarshal failed: %v\nXML:\n%s", err, utf8XML)
	}
	if parsed.Actions.Exec.Command != exePath {
		t.Fatalf("Command = %q, want %q", parsed.Actions.Exec.Command, exePath)
	}
	if parsed.Actions.Exec.Arguments != "--autostart" {
		t.Fatalf("Arguments = %q, want --autostart", parsed.Actions.Exec.Arguments)
	}
	if parsed.Actions.Exec.WorkingDirectory != workDir {
		t.Fatalf("WorkingDirectory = %q, want %q", parsed.Actions.Exec.WorkingDirectory, workDir)
	}
	if parsed.Settings.DisallowStartIfOnBatteries || parsed.Settings.StopIfGoingOnBatteries {
		t.Fatalf("expected battery limits disabled, got %+v", parsed.Settings)
	}
	if parsed.Settings.ExecutionTimeLimit != "PT0S" {
		t.Fatalf("ExecutionTimeLimit = %q, want PT0S", parsed.Settings.ExecutionTimeLimit)
	}
}
