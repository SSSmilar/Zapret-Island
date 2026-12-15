//go:build windows

package autostart

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"

	"golang.org/x/sys/windows"
)

// TaskName is the scheduled task identifier registered in Windows Task Scheduler.
const TaskName = "ZapretIsland"

// ResolveExecutable returns the resolved absolute path of the current executable
// and its containing directory.
func ResolveExecutable() (exePath string, workDir string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
		exe = resolved
	}
	if abs, err := filepath.Abs(exe); err == nil && abs != "" {
		exe = abs
	}
	return exe, filepath.Dir(exe), nil
}

// CurrentUserID returns the current Windows account name (DOMAIN\User or USERNAME).
func CurrentUserID() string {
	if u, err := user.Current(); err == nil && strings.TrimSpace(u.Username) != "" {
		return strings.TrimSpace(u.Username)
	}
	username := strings.TrimSpace(os.Getenv("USERNAME"))
	domain := strings.TrimSpace(os.Getenv("USERDOMAIN"))
	if domain != "" && username != "" {
		return domain + `\` + username
	}
	return username
}

// BuildTaskXML generates a UTF-16LE (with BOM) Windows Task Scheduler 1.2 XML
// definition configuring HighestAvailable elevation, battery-friendly execution,
// unlimited runtime, and `--autostart` in the executable's directory.
func BuildTaskXML(userID, exePath, workDir string) ([]byte, error) {
	exePath = strings.TrimSpace(exePath)
	if exePath == "" {
		return nil, errors.New("executable path is empty")
	}
	workDir = strings.TrimSpace(workDir)
	if workDir == "" {
		workDir = filepath.Dir(exePath)
	}
	userID = strings.TrimSpace(userID)

	triggerUser := ""
	principalUser := ""
	if userID != "" {
		escapedUser := xmlEscape(userID)
		triggerUser = fmt.Sprintf("\r\n      <UserId>%s</UserId>", escapedUser)
		principalUser = fmt.Sprintf("\r\n      <UserId>%s</UserId>", escapedUser)
	}

	xmlStr := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <Triggers>
    <LogonTrigger>
      <Enabled>true</Enabled>%s
    </LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author">%s
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>true</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%s</Command>
      <Arguments>--autostart</Arguments>
      <WorkingDirectory>%s</WorkingDirectory>
    </Exec>
  </Actions>
</Task>
`, triggerUser, principalUser, xmlEscape(exePath), xmlEscape(workDir))

	return encodeUTF16LEWithBOM(xmlStr), nil
}

// Enable registers or updates the ZapretIsland scheduled task in Windows Task Scheduler.
func Enable(customExePath string) error {
	var exePath, workDir string
	if strings.TrimSpace(customExePath) != "" {
		exePath = strings.TrimSpace(customExePath)
		if abs, err := filepath.Abs(exePath); err == nil && abs != "" {
			exePath = abs
		}
		workDir = filepath.Dir(exePath)
	} else {
		var err error
		exePath, workDir, err = ResolveExecutable()
		if err != nil {
			return fmt.Errorf("не удалось определить путь к exe: %w", err)
		}
	}

	data, err := BuildTaskXML(CurrentUserID(), exePath, workDir)
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp("", "zapret-island-task-*.xml")
	if err != nil {
		return fmt.Errorf("не удалось создать временный XML задачи: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}

	if _, err := runSchtasks("/Create", "/TN", TaskName, "/XML", tmpPath, "/F"); err != nil {
		return fmt.Errorf("не удалось создать задачу в Планировщике (нужны права администратора)")
	}
	return nil
}

// Disable removes the ZapretIsland scheduled task from Windows Task Scheduler.
func Disable() error {
	if !IsEnabled() {
		return nil
	}
	if _, err := runSchtasks("/Delete", "/TN", TaskName, "/F"); err != nil {
		if !IsEnabled() {
			return nil
		}
		return fmt.Errorf("не удалось удалить задачу из Планировщика")
	}
	return nil
}

// IsEnabled checks whether the ZapretIsland scheduled task currently exists.
func IsEnabled() bool {
	_, err := runSchtasks("/Query", "/TN", TaskName)
	return err == nil
}

func runSchtasks(args ...string) (string, error) {
	cmd := exec.Command("schtasks.exe", args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: windows.CREATE_NO_WINDOW,
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func encodeUTF16LEWithBOM(s string) []byte {
	runes := utf16.Encode([]rune(s))
	buf := make([]byte, 2+len(runes)*2)
	buf[0] = 0xFF
	buf[1] = 0xFE
	for i, r := range runes {
		buf[2+i*2] = byte(r)
		buf[2+i*2+1] = byte(r >> 8)
	}
	return buf
}
