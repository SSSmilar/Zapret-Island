//go:build windows

package runner

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// WinDivertStatus reports the state of the WinDivert kernel driver service via Windows SCM.
type WinDivertStatus struct {
	Installed   bool   `json:"installed"`
	Running     bool   `json:"running"`
	ServiceName string `json:"service_name"`
	State       string `json:"state"`
}

var winDivertServiceCandidates = []string{
	"WinDivert",
	"WinDivert14",
	"WinDivert1.4",
	"WinDivert64",
}

// QueryWinDivertStatus queries Windows Service Control Manager for WinDivert driver state.
func QueryWinDivertStatus() WinDivertStatus {
	scm, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return WinDivertStatus{
			Installed: false,
			Running:   false,
			State:     "Unknown",
		}
	}
	defer windows.CloseServiceHandle(scm)

	for _, name := range winDivertServiceCandidates {
		namePtr, err := windows.UTF16PtrFromString(name)
		if err != nil {
			continue
		}
		svc, err := windows.OpenService(scm, namePtr, windows.SERVICE_QUERY_STATUS)
		if err != nil {
			continue
		}

		var ssp windows.SERVICE_STATUS_PROCESS
		var needed uint32
		qErr := windows.QueryServiceStatusEx(
			svc,
			windows.SC_STATUS_PROCESS_INFO,
			(*byte)(unsafe.Pointer(&ssp)),
			uint32(unsafe.Sizeof(ssp)),
			&needed,
		)
		_ = windows.CloseServiceHandle(svc)
		if qErr != nil {
			continue
		}

		stateStr := mapServiceState(ssp.CurrentState)
		return WinDivertStatus{
			Installed:   true,
			Running:     ssp.CurrentState == windows.SERVICE_RUNNING,
			ServiceName: name,
			State:       stateStr,
		}
	}

	return WinDivertStatus{
		Installed:   false,
		Running:     false,
		ServiceName: "WinDivert",
		State:       "Stopped",
	}
}

func mapServiceState(state uint32) string {
	switch state {
	case windows.SERVICE_RUNNING:
		return "Running"
	case windows.SERVICE_STOPPED:
		return "Stopped"
	case windows.SERVICE_START_PENDING:
		return "Starting"
	case windows.SERVICE_STOP_PENDING:
		return "Stopping"
	case windows.SERVICE_PAUSED:
		return "Paused"
	default:
		return "Stopped"
	}
}
