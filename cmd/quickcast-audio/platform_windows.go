package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// First build documented to support process loopback capture.
const minBuild = 20348

func checkSupported() error {
	if v := windows.RtlGetVersion(); v.BuildNumber < minBuild {
		return fmt.Errorf("o Windows build %d não permite excluir um aplicativo da captura; é necessário o Windows 11", v.BuildNumber)
	}
	return nil
}

func messageBox(title, text string, flags uint32) int32 {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	m, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return 0
	}
	ret, _ := windows.MessageBox(0, m, t, flags|windows.MB_SETFOREGROUND|windows.MB_TOPMOST)
	return ret
}

func askOrigin(origin string) bool {
	const idYes = 6
	return messageBox("QuickCast Audio",
		"Permitir que este site receba o áudio do seu PC (exceto Discord)?\n\n"+origin+
			"\n\nPermita apenas se este for o seu QuickCast.",
		windows.MB_YESNO|windows.MB_ICONWARNING|windows.MB_DEFBUTTON2) == idYes
}

func alert(title, text string) { messageBox(title, text, windows.MB_OK|windows.MB_ICONERROR) }

func listProcesses() ([]process, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)

	var procs []process
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		procs = append(procs, process{entry.ProcessID, entry.ParentProcessID, windows.UTF16ToString(entry.ExeFile[:])})
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, err
	}
	return procs, nil
}

// capture records the system mix without the excluded application, following it
// as it is opened, closed or restarted.
func capture(ctx context.Context, exclude []string, onPCM func([]byte), onTarget func(string)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err != nil && !errors.Is(err, windows.Errno(1)) { // S_FALSE
		return fmt.Errorf("CoInitializeEx: %w", err)
	}
	defer windows.CoUninitialize()

	procs, err := listProcesses()
	if err != nil {
		return fmt.Errorf("listar processos: %w", err)
	}
	var target atomic.Pointer[process]
	root, _ := findRoot(procs, exclude)
	target.Store(&root)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				if procs, err := listProcesses(); err == nil {
					root, _ := findRoot(procs, exclude)
					target.Store(&root)
				}
			}
		}
	}()

	failures := 0
	for ctx.Err() == nil {
		current := *target.Load()
		pid := current.pid
		if pid == 0 {
			// The API always needs a process; this one never plays anything.
			pid = uint32(os.Getpid())
		}
		onTarget(current.name)

		started := time.Now()
		err := captureExcluding(pid, onPCM, func() bool {
			return ctx.Err() != nil || target.Load().pid != current.pid
		})
		if err == nil {
			failures = 0
			continue
		}
		// The application may have exited, or the audio service restarted.
		if time.Since(started) > 10*time.Second {
			failures = 0
		}
		if failures++; failures >= 5 {
			return err
		}
		select {
		case <-ctx.Done():
		case <-time.After(time.Second):
		}
	}
	return nil
}
