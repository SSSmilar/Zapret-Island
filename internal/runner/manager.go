//go:build windows

package runner

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const maxLogLines = 50

// Status describes the current state of winws.exe / winws2.exe and WinDivert.
type Status struct {
	Running      bool            `json:"running"`
	StrategyName string          `json:"strategy_name"`
	FileName     string          `json:"file_name"`
	BinaryName   string          `json:"binary_name"`
	PID          uint32          `json:"pid"`
	StartedAt    int64           `json:"started_at"`
	UptimeSec    int64           `json:"uptime_sec"`
	WinDivert    WinDivertStatus `json:"win_divert"`
	LastError    string          `json:"last_error,omitempty"`
	Logs         []string        `json:"logs,omitempty"`
}

// Manager handles strategy discovery, fsnotify updates, and direct winws.exe lifecycle
// bound to a Windows Job Object without ever invoking cmd.exe.
type Manager struct {
	mu           sync.RWMutex
	zapretDir    string
	extraVars    map[string]string
	strategies   []Strategy
	active       Strategy
	running      bool
	pid          uint32
	startedAt    time.Time
	procHandle   windows.Handle
	job          *JobObject
	stopping     bool
	lastError    string
	logs         []string
	watcher      *DirWatcher
	onStatus     func(Status)
	onStrategies func([]Strategy)
}

// NewManager initializes a Manager for zapretDir.
func NewManager(zapretDir string, extraVars map[string]string) *Manager {
	varsCopy := make(map[string]string, len(extraVars))
	for k, v := range extraVars {
		varsCopy[k] = v
	}
	m := &Manager{
		zapretDir: zapretDir,
		extraVars: varsCopy,
		logs:      make([]string, 0, maxLogLines),
	}

	_, _ = m.Rescan()

	dw, err := NewDirWatcher(zapretDir, func() {
		_, _ = m.Rescan()
	})
	if err == nil {
		m.watcher = dw
	}
	return m
}

// SetCallbacks registers optional listeners for status and strategy list updates.
func (m *Manager) SetCallbacks(onStatus func(Status), onStrategies func([]Strategy)) {
	m.mu.Lock()
	m.onStatus = onStatus
	m.onStrategies = onStrategies
	m.mu.Unlock()
}

// UpdateDir changes the scanned zapret directory and triggers a rescan.
func (m *Manager) UpdateDir(dir string, extraVars map[string]string) ([]Strategy, error) {
	m.mu.Lock()
	m.zapretDir = dir
	if extraVars != nil {
		m.extraVars = make(map[string]string, len(extraVars))
		for k, v := range extraVars {
			m.extraVars[k] = v
		}
	}
	watcher := m.watcher
	m.mu.Unlock()

	if watcher != nil {
		_ = watcher.UpdateDir(dir)
	}
	return m.Rescan()
}

// Rescan scans zapret_dir for valid winws.exe .bat strategies.
func (m *Manager) Rescan() ([]Strategy, error) {
	m.mu.RLock()
	dir := m.zapretDir
	vars := m.extraVars
	m.mu.RUnlock()

	list, err := ScanDir(dir, vars)
	if err != nil {
		m.mu.Lock()
		m.lastError = err.Error()
		cb := m.onStrategies
		m.mu.Unlock()
		if cb != nil {
			cb(nil)
		}
		return nil, err
	}

	m.mu.Lock()
	m.strategies = list
	cb := m.onStrategies
	out := append([]Strategy(nil), list...)
	m.mu.Unlock()

	if cb != nil {
		cb(out)
	}
	return out, nil
}

// GetStrategies returns a copy of the currently discovered strategies.
func (m *Manager) GetStrategies() []Strategy {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Strategy, len(m.strategies))
	copy(out, m.strategies)
	return out
}

// FindStrategy finds a strategy by FileName or Name (case-insensitive).
func (m *Manager) FindStrategy(nameOrFile string) (Strategy, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.strategies {
		if strings.EqualFold(s.FileName, nameOrFile) || strings.EqualFold(s.Name, nameOrFile) {
			return s, true
		}
	}
	return Strategy{}, false
}

// Start launches winws.exe directly (CREATE_NO_WINDOW + Job Object) for the given strategy.
func (m *Manager) Start(fileName string) error {
	strategy, ok := m.FindStrategy(fileName)
	if !ok {
		// Try rescanning once in case the file was just added.
		if _, err := m.Rescan(); err == nil {
			strategy, ok = m.FindStrategy(fileName)
		}
		if !ok {
			return fmt.Errorf("strategy %q not found", fileName)
		}
	}

	if _, err := os.Stat(strategy.WinwsPath); err != nil {
		errMsg := fmt.Sprintf("%s not found at %s: %v", strategy.BinaryName, strategy.WinwsPath, err)
		m.setError(errMsg)
		return errors.New(errMsg)
	}

	// Stop any active managed process and clean up stray external winws.exe / winws2.exe instances.
	if err := m.Stop(); err != nil {
		return err
	}
	if _, killErr := KillStrayWinws(0); killErr != nil {
		m.appendLog(fmt.Sprintf("warning killing stray winws process: %v", killErr))
	}

	job, err := NewJobObject()
	if err != nil {
		m.setError(err.Error())
		return err
	}

	readPipe, writePipe, err := createInheritablePipe()
	if err != nil {
		_ = job.TerminateAndClose()
		m.setError(err.Error())
		return err
	}

	cmdLine := BuildWindowsCommandLine(strategy.WinwsPath, strategy.Args)
	cmdLinePtr, err := windows.UTF16PtrFromString(cmdLine)
	if err != nil {
		_ = readPipe.Close()
		_ = writePipe.Close()
		_ = job.TerminateAndClose()
		return err
	}
	exePtr, err := windows.UTF16PtrFromString(strategy.WinwsPath)
	if err != nil {
		_ = readPipe.Close()
		_ = writePipe.Close()
		_ = job.TerminateAndClose()
		return err
	}
	m.mu.RLock()
	workDir := m.zapretDir
	m.mu.RUnlock()
	if strings.TrimSpace(workDir) == "" {
		workDir = strategy.WorkDir
	}
	if strings.TrimSpace(workDir) == "" {
		workDir = filepath.Dir(strategy.FilePath)
	}
	if absWorkDir, absErr := filepath.Abs(workDir); absErr == nil {
		workDir = absWorkDir
	}
	workDirPtr, err := windows.UTF16PtrFromString(workDir)
	if err != nil {
		_ = readPipe.Close()
		_ = writePipe.Close()
		_ = job.TerminateAndClose()
		return err
	}

	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = windows.STARTF_USESTDHANDLES | windows.STARTF_USESHOWWINDOW
	si.ShowWindow = windows.SW_HIDE
	writeHandle := windows.Handle(writePipe.Fd())
	si.StdOutput = writeHandle
	si.StdErr = writeHandle

	var pi windows.ProcessInformation
	flags := uint32(windows.CREATE_NO_WINDOW | windows.CREATE_SUSPENDED)
	if err := windows.CreateProcess(
		exePtr,
		cmdLinePtr,
		nil,
		nil,
		true,
		flags,
		nil,
		workDirPtr,
		&si,
		&pi,
	); err != nil {
		_ = readPipe.Close()
		_ = writePipe.Close()
		_ = job.TerminateAndClose()
		errMsg := fmt.Sprintf("CreateProcess(%s): %v", strategy.WinwsPath, err)
		m.setError(errMsg)
		return errors.New(errMsg)
	}

	// Close the parent's copy of the write pipe so readPipe sees EOF on child exit.
	_ = writePipe.Close()

	// Bind the suspended process to the Job Object before resuming its main thread.
	if err := job.AssignProcess(pi.Process); err != nil {
		_ = windows.TerminateProcess(pi.Process, 1)
		_ = windows.CloseHandle(pi.Thread)
		_ = windows.CloseHandle(pi.Process)
		_ = readPipe.Close()
		_ = job.TerminateAndClose()
		m.setError(err.Error())
		return err
	}

	if _, err := windows.ResumeThread(pi.Thread); err != nil {
		_ = windows.CloseHandle(pi.Thread)
		_ = windows.CloseHandle(pi.Process)
		_ = readPipe.Close()
		_ = job.TerminateAndClose()
		errMsg := fmt.Sprintf("ResumeThread: %v", err)
		m.setError(errMsg)
		return errors.New(errMsg)
	}
	_ = windows.CloseHandle(pi.Thread)

	now := time.Now()
	m.mu.Lock()
	m.job = job
	m.procHandle = pi.Process
	m.pid = pi.ProcessId
	m.startedAt = now
	m.active = strategy
	m.running = true
	m.stopping = false
	m.lastError = ""
	m.logs = m.logs[:0]
	m.mu.Unlock()

	m.appendLog(fmt.Sprintf("Started %s (PID %d)", strategy.FileName, pi.ProcessId))
	m.appendLog("CMD: " + cmdLine)
	go m.consumeOutput(readPipe)
	go m.waitProcess(pi.Process, pi.ProcessId)
	m.emitStatus()

	return nil
}

// Stop terminates the active winws.exe process cleanly via its Job Object.
func (m *Manager) Stop() error {
	m.mu.Lock()
	job := m.job
	proc := m.procHandle
	wasRunning := m.running
	if wasRunning {
		m.stopping = true
	}
	m.job = nil
	m.procHandle = 0
	m.running = false
	m.pid = 0
	m.startedAt = time.Time{}
	m.mu.Unlock()

	if job != nil {
		if err := job.TerminateAndClose(); err != nil {
			m.setError(err.Error())
		}
	}
	if proc != 0 {
		_, _ = windows.WaitForSingleObject(proc, 3000)
		_ = windows.CloseHandle(proc)
	}
	if wasRunning {
		m.appendLog("Stopped winws")
		m.emitStatus()
	}
	return nil
}

// SwitchStrategy stops the current strategy (if any), waits briefly, and launches fileName.
func (m *Manager) SwitchStrategy(fileName string) error {
	if err := m.Stop(); err != nil {
		return err
	}
	time.Sleep(200 * time.Millisecond)
	return m.Start(fileName)
}

// GetStatus returns the current runtime status including live WinDivert driver state.
func (m *Manager) GetStatus() Status {
	m.mu.RLock()
	binName := m.active.BinaryName
	if binName == "" {
		binName = "winws.exe"
	}
	st := Status{
		Running:      m.running,
		StrategyName: m.active.Name,
		FileName:     m.active.FileName,
		BinaryName:   binName,
		PID:          m.pid,
		LastError:    m.lastError,
		Logs:         append([]string(nil), m.logs...),
	}
	if m.running && !m.startedAt.IsZero() {
		st.StartedAt = m.startedAt.Unix()
		st.UptimeSec = int64(time.Since(m.startedAt).Seconds())
	}
	m.mu.RUnlock()

	st.WinDivert = QueryWinDivertStatus()
	return st
}

// Close shuts down the directory watcher and stops any running winws.exe.
func (m *Manager) Close() error {
	var errs []error
	if m.watcher != nil {
		if err := m.watcher.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if err := m.Stop(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (m *Manager) waitProcess(proc windows.Handle, pid uint32) {
	_, _ = windows.WaitForSingleObject(proc, windows.INFINITE)

	var exitCode uint32
	_ = windows.GetExitCodeProcess(proc, &exitCode)

	m.mu.Lock()
	// Check if Stop() already took ownership of procHandle.
	if m.procHandle != proc {
		m.mu.Unlock()
		return
	}
	wasStopping := m.stopping
	job := m.job
	m.job = nil
	m.procHandle = 0
	m.running = false
	m.pid = 0
	m.startedAt = time.Time{}
	binName := m.active.BinaryName
	if binName == "" {
		binName = "winws.exe"
	}
	if !wasStopping && exitCode != 0 {
		m.lastError = fmt.Sprintf("%s (PID %d) exited with code %d", binName, pid, exitCode)
	}
	m.mu.Unlock()

	_ = windows.CloseHandle(proc)
	if job != nil {
		_ = job.TerminateAndClose()
	}

	if !wasStopping {
		m.appendLog(fmt.Sprintf("%s exited unexpectedly (code %d)", binName, exitCode))
		m.emitStatus()
	}
}

func (m *Manager) consumeOutput(r io.ReadCloser) {
	defer r.Close()
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 16*1024)
	scanner.Buffer(buf, 64*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			m.appendLog(line)
		}
	}
}

func (m *Manager) appendLog(line string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.logs) >= maxLogLines {
		copy(m.logs, m.logs[1:])
		m.logs = m.logs[:maxLogLines-1]
	}
	m.logs = append(m.logs, line)
}

func (m *Manager) setError(msg string) {
	m.mu.Lock()
	m.lastError = msg
	m.mu.Unlock()
	m.appendLog("ERROR: " + msg)
	m.emitStatus()
}

func (m *Manager) emitStatus() {
	m.mu.RLock()
	cb := m.onStatus
	m.mu.RUnlock()
	if cb != nil {
		cb(m.GetStatus())
	}
}

func createInheritablePipe() (*os.File, *os.File, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, fmt.Errorf("os.Pipe: %w", err)
	}
	if err := windows.SetHandleInformation(windows.Handle(r.Fd()), windows.HANDLE_FLAG_INHERIT, 0); err != nil {
		_ = r.Close()
		_ = w.Close()
		return nil, nil, fmt.Errorf("SetHandleInformation(read): %w", err)
	}
	if err := windows.SetHandleInformation(windows.Handle(w.Fd()), windows.HANDLE_FLAG_INHERIT, windows.HANDLE_FLAG_INHERIT); err != nil {
		_ = r.Close()
		_ = w.Close()
		return nil, nil, fmt.Errorf("SetHandleInformation(write): %w", err)
	}
	return r, w, nil
}
