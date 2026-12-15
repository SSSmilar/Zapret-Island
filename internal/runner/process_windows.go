//go:build windows

package runner

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// FindWinwsPIDs returns PIDs of all currently running winws.exe processes.
func FindWinwsPIDs() ([]uint32, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot: %w", err)
	}
	defer windows.CloseHandle(snap)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	if err := windows.Process32First(snap, &entry); err != nil {
		return nil, fmt.Errorf("Process32First: %w", err)
	}

	var pids []uint32
	for {
		exeName := windows.UTF16ToString(entry.ExeFile[:])
		if isWinwsExeName(exeName) {
			pids = append(pids, entry.ProcessID)
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return pids, nil
}

func isWinwsExeName(exeName string) bool {
	return strings.EqualFold(exeName, "winws.exe") || strings.EqualFold(exeName, "winws2.exe")
}

// KillStrayWinws terminates any running winws.exe processes other than excludePID.
func KillStrayWinws(excludePID uint32) (int, error) {
	pids, err := FindWinwsPIDs()
	if err != nil {
		return 0, err
	}

	killed := 0
	var firstErr error
	for _, pid := range pids {
		if pid == 0 || pid == excludePID {
			continue
		}
		h, openErr := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid)
		if openErr != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("OpenProcess(%d): %w", pid, openErr)
			}
			continue
		}
		termErr := windows.TerminateProcess(h, 1)
		if termErr == nil {
			_, _ = windows.WaitForSingleObject(h, 2000)
			killed++
		} else if firstErr == nil {
			firstErr = fmt.Errorf("TerminateProcess(%d): %w", pid, termErr)
		}
		_ = windows.CloseHandle(h)
	}
	return killed, firstErr
}
