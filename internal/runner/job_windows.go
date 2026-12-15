//go:build windows

package runner

import (
	"fmt"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// JobObject wraps a Windows Job Object configured with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
// so that winws.exe is guaranteed to be terminated by the OS kernel if Zapret Island exits or crashes.
type JobObject struct {
	mu     sync.Mutex
	handle windows.Handle
}

// NewJobObject creates a Windows Job Object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE.
func NewJobObject() (*JobObject, error) {
	handle, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("CreateJobObject: %w", err)
	}

	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

	if _, err := windows.SetInformationJobObject(
		handle,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		_ = windows.CloseHandle(handle)
		return nil, fmt.Errorf("SetInformationJobObject: %w", err)
	}

	return &JobObject{handle: handle}, nil
}

// AssignProcess binds a Windows process handle to this Job Object.
func (j *JobObject) AssignProcess(processHandle windows.Handle) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.handle == 0 {
		return fmt.Errorf("job object is closed")
	}
	if err := windows.AssignProcessToJobObject(j.handle, processHandle); err != nil {
		return fmt.Errorf("AssignProcessToJobObject: %w", err)
	}
	return nil
}

// TerminateAndClose forcefully terminates all processes in the job and closes the handle.
// Safe to call multiple times.
func (j *JobObject) TerminateAndClose() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.handle == 0 {
		return nil
	}
	termErr := windows.TerminateJobObject(j.handle, 0)
	closeErr := windows.CloseHandle(j.handle)
	j.handle = 0
	if termErr != nil {
		return termErr
	}
	return closeErr
}
