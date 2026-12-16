//go:build windows

package winui

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	hkeyCurrentUser   = 0x80000001
	keySetValue       = 0x0002
	keyQueryValue     = 0x0001
	regSZ             = 1
	errorAlreadyExist = 183

	cfUnicodeText = 13
	gmemMoveable  = 0x0002
	swShowNormal  = 1
)

const runSubKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValueName = "QuickCast"

var (
	advapi32            = syscall.NewLazyDLL("advapi32.dll")
	shell32             = syscall.NewLazyDLL("shell32.dll")
	user32              = syscall.NewLazyDLL("user32.dll")
	kernel32            = syscall.NewLazyDLL("kernel32.dll")
	procRegCreateKeyExW = advapi32.NewProc("RegCreateKeyExW")
	procRegSetValueExW  = advapi32.NewProc("RegSetValueExW")
	procRegDeleteValueW = advapi32.NewProc("RegDeleteValueW")
	procRegQueryValueEx = advapi32.NewProc("RegQueryValueExW")
	procRegCloseKey     = advapi32.NewProc("RegCloseKey")
	procCreateMutexW    = kernel32.NewProc("CreateMutexW")
	procGlobalAlloc     = kernel32.NewProc("GlobalAlloc")
	procGlobalLock      = kernel32.NewProc("GlobalLock")
	procGlobalUnlock    = kernel32.NewProc("GlobalUnlock")
	procGlobalFree      = kernel32.NewProc("GlobalFree")
	procRtlMoveMemory   = kernel32.NewProc("RtlMoveMemory")
	procOpenClipboard   = user32.NewProc("OpenClipboard")
	procEmptyClipboard  = user32.NewProc("EmptyClipboard")
	procSetClipboard    = user32.NewProc("SetClipboardData")
	procCloseClipboard  = user32.NewProc("CloseClipboard")
	procShellExecuteW   = shell32.NewProc("ShellExecuteW")
)

// AcquireSingleInstance creates a per-user named mutex so only one tray agent runs at a time.
// Returns (handle, true, nil) if this process is the single instance, or (0, false, nil) if another is running.
func AcquireSingleInstance() (uintptr, bool, error) {
	name, _ := syscall.UTF16PtrFromString(`Local\QuickCastAgentSingleInstance`)
	h, _, err := procCreateMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return 0, false, err
	}
	if err == syscall.Errno(errorAlreadyExist) {
		_ = syscall.CloseHandle(syscall.Handle(h))
		return 0, false, nil
	}
	return h, true, nil
}

// ReleaseSingleInstance closes the mutex handle on exit.
func ReleaseSingleInstance(h uintptr) {
	if h != 0 {
		_ = syscall.CloseHandle(syscall.Handle(h))
	}
}

// SetAutostart adds or removes the HKCU Run entry (no admin privileges required).
func SetAutostart(enable bool) error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return err
	}

	subKeyPtr, _ := syscall.UTF16PtrFromString(runSubKey)
	valNamePtr, _ := syscall.UTF16PtrFromString(runValueName)

	var hKey uintptr
	rc, _, _ := procRegCreateKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKeyPtr)),
		0,
		0,
		0,
		keySetValue|keyQueryValue,
		0,
		uintptr(unsafe.Pointer(&hKey)),
		0,
	)
	if rc != 0 {
		return fmt.Errorf("RegCreateKeyExW failed with code %d", rc)
	}
	defer procRegCloseKey.Call(hKey)

	if !enable {
		_, _, _ = procRegDeleteValueW.Call(hKey, uintptr(unsafe.Pointer(valNamePtr)))
		return nil
	}

	cmd := fmt.Sprintf(`"%s" --background`, exePath)
	utf16Val := utf16.Encode([]rune(cmd + "\x00"))
	rc, _, _ = procRegSetValueExW.Call(
		hKey,
		uintptr(unsafe.Pointer(valNamePtr)),
		0,
		regSZ,
		uintptr(unsafe.Pointer(&utf16Val[0])),
		uintptr(len(utf16Val)*2),
	)
	if rc != 0 {
		return fmt.Errorf("RegSetValueExW failed with code %d", rc)
	}
	return nil
}

// IsAutostartEnabled checks whether the HKCU Run entry exists.
func IsAutostartEnabled() bool {
	subKeyPtr, _ := syscall.UTF16PtrFromString(runSubKey)
	valNamePtr, _ := syscall.UTF16PtrFromString(runValueName)

	var hKey uintptr
	rc, _, _ := procRegCreateKeyExW.Call(
		hkeyCurrentUser,
		uintptr(unsafe.Pointer(subKeyPtr)),
		0,
		0,
		0,
		keyQueryValue,
		0,
		uintptr(unsafe.Pointer(&hKey)),
		0,
	)
	if rc != 0 {
		return false
	}
	defer procRegCloseKey.Call(hKey)

	var dataLen uint32
	rc, _, _ = procRegQueryValueEx.Call(
		hKey,
		uintptr(unsafe.Pointer(valNamePtr)),
		0,
		0,
		0,
		uintptr(unsafe.Pointer(&dataLen)),
	)
	return rc == 0 && dataLen > 0
}

// CopyToClipboard copies UTF-16 text into the Windows clipboard.
func CopyToClipboard(text string) error {
	r, _, err := procOpenClipboard.Call(0)
	if r == 0 {
		return fmt.Errorf("OpenClipboard failed: %w", err)
	}
	defer procCloseClipboard.Call()

	_, _, _ = procEmptyClipboard.Call()

	u16 := utf16.Encode([]rune(text + "\x00"))
	byteLen := uintptr(len(u16) * 2)

	hMem, _, err := procGlobalAlloc.Call(gmemMoveable, byteLen)
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed: %w", err)
	}

	ptr, _, err := procGlobalLock.Call(hMem)
	if ptr == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed: %w", err)
	}

	_, _, _ = procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&u16[0])), byteLen)
	procGlobalUnlock.Call(hMem)

	res, _, err := procSetClipboard.Call(cfUnicodeText, hMem)
	if res == 0 {
		procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed: %w", err)
	}
	return nil
}

// OpenURL opens a URL in the user's default browser cleanly without a console window.
func OpenURL(rawURL string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	target, _ := syscall.UTF16PtrFromString(rawURL)
	_, _, _ = procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(target)),
		0,
		0,
		swShowNormal,
	)
}
