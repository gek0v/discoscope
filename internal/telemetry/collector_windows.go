//go:build windows

package telemetry

import (
	"syscall"
	"time"
	"unsafe"
)

const collectorSupported = true

var (
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")

	procCreateToolhelp32Snapshot = modKernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW          = modKernel32.NewProc("Process32FirstW")
	procProcess32NextW           = modKernel32.NewProc("Process32NextW")
	procOpenProcess              = modKernel32.NewProc("OpenProcess")
	procGetProcessIoCounters     = modKernel32.NewProc("GetProcessIoCounters")
	procCloseHandle              = modKernel32.NewProc("CloseHandle")
)

const (
	th32csSnapProcess = 0x00000002

	processQueryInformation        = 0x0400
	processQueryLimitedInformation = 0x1000

	invalidHandleValue = ^uintptr(0)
	maxPath            = 260
)

type processEntry32W struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [maxPath]uint16
}

type ioCounters struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

// getRawProcessIO collects IO metrics directly from Windows APIs.
func getRawProcessIO() ([]RawProcessIO, error) {
	now := time.Now()

	hSnapshot, _, err := procCreateToolhelp32Snapshot.Call(uintptr(th32csSnapProcess), 0)
	if hSnapshot == invalidHandleValue || hSnapshot == 0 {
		return nil, err
	}
	defer procCloseHandle.Call(hSnapshot)

	var entry processEntry32W
	entry.dwSize = uint32(unsafe.Sizeof(entry))

	ret, _, err := procProcess32FirstW.Call(hSnapshot, uintptr(unsafe.Pointer(&entry)))
	if ret == 0 {
		return nil, err
	}

	var results []RawProcessIO

	for {
		pid := entry.th32ProcessID
		name := syscall.UTF16ToString(entry.szExeFile[:])

		// System Idle Process (PID 0) cannot be opened; skip to avoid unnecessary errors
		if pid != 0 {
			// Try OpenProcess with PROCESS_QUERY_LIMITED_INFORMATION first, fallback to PROCESS_QUERY_INFORMATION
			hProcess, _, _ := procOpenProcess.Call(uintptr(processQueryLimitedInformation), 0, uintptr(pid))
			if hProcess == 0 {
				hProcess, _, _ = procOpenProcess.Call(uintptr(processQueryInformation), 0, uintptr(pid))
			}

			if hProcess != 0 {
				var io ioCounters
				retIO, _, _ := procGetProcessIoCounters.Call(hProcess, uintptr(unsafe.Pointer(&io)))
				procCloseHandle.Call(hProcess)

				if retIO != 0 {
					results = append(results, RawProcessIO{
						PID:        pid,
						Name:       name,
						ReadBytes:  io.ReadTransferCount,
						WriteBytes: io.WriteTransferCount,
						SampleTime: now,
					})
				}
			}
		}

		ret, _, _ = procProcess32NextW.Call(hSnapshot, uintptr(unsafe.Pointer(&entry)))
		if ret == 0 {
			break
		}
	}

	return results, nil
}
