//go:build windows

package capture

import (
	"strings"
	"syscall"
	"unsafe"
)

const th32csSnapProcess = 0x00000002

type processEntry32W struct {
	Size            uint32
	CntUsage        uint32
	ProcessID       uint32
	DefaultHeapID   uintptr
	ModuleID        uint32
	CntThreads      uint32
	ParentProcessID uint32
	PriClassBase    int32
	Flags           uint32
	ExeFile         [260]uint16
}

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procCreateToolhelp32Snap = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32FirstW      = kernel32.NewProc("Process32FirstW")
	procProcess32NextW       = kernel32.NewProc("Process32NextW")
)

type procNode struct {
	pid    uint32
	ppid   uint32
	exe    string
	exeLow string
}

// FindRootProcessPID finds the root process ID matching any executable name in
// targetNames (case-insensitive, e.g. "Discord.exe"). For multi-process Electron
// apps like Discord, walking up to the root matched parent ensures Windows
// PROCESS_LOOPBACK_MODE_EXCLUDE_TARGET_PROCESS_TREE excludes the entire process
// tree including Chromium's audio utility process.
func FindRootProcessPID(targetNames []string) (uint32, string) {
	if len(targetNames) == 0 {
		return 0, ""
	}
	targets := make(map[string]struct{}, len(targetNames))
	for _, n := range targetNames {
		if trimmed := strings.ToLower(strings.TrimSpace(n)); trimmed != "" {
			targets[trimmed] = struct{}{}
		}
	}
	if len(targets) == 0 {
		return 0, ""
	}

	snap, _, _ := procCreateToolhelp32Snap.Call(th32csSnapProcess, 0)
	if snap == 0 || snap == ^uintptr(0) {
		return 0, ""
	}
	defer syscall.CloseHandle(syscall.Handle(snap))

	var entry processEntry32W
	entry.Size = uint32(unsafe.Sizeof(entry))
	r, _, _ := procProcess32FirstW.Call(snap, uintptr(unsafe.Pointer(&entry)))
	if r == 0 {
		return 0, ""
	}

	matched := make(map[uint32]procNode)
	for {
		name := syscall.UTF16ToString(entry.ExeFile[:])
		low := strings.ToLower(name)
		if _, ok := targets[low]; ok {
			matched[entry.ProcessID] = procNode{
				pid:    entry.ProcessID,
				ppid:   entry.ParentProcessID,
				exe:    name,
				exeLow: low,
			}
		}
		r, _, _ = procProcess32NextW.Call(snap, uintptr(unsafe.Pointer(&entry)))
		if r == 0 {
			break
		}
	}

	if len(matched) == 0 {
		return 0, ""
	}

	// Prefer the matched process whose parent is NOT itself a matched process
	// (the root Electron launcher process). If multiple roots exist, pick lowest PID.
	var best procNode
	for _, node := range matched {
		if _, parentMatched := matched[node.ppid]; !parentMatched {
			if best.pid == 0 || node.pid < best.pid {
				best = node
			}
		}
	}
	if best.pid != 0 {
		return best.pid, best.exe
	}

	// Fallback: walk parent chain of first entry.
	for _, node := range matched {
		if best.pid == 0 || node.pid < best.pid {
			best = node
		}
	}
	return best.pid, best.exe
}
