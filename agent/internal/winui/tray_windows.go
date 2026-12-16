//go:build windows

package winui

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	wmUser          = 0x0400
	wmTrayCallback  = wmUser + 1
	wmRefreshTray   = wmUser + 2
	wmDestroy       = 0x0002
	wmCommand       = 0x0111
	wmLButtonDblClk = 0x0203
	wmRButtonUp     = 0x0205

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004
	nifInfo    = 0x00000010

	niifInfo  = 0x00000001
	niifError = 0x00000003

	mfString    = 0x00000000
	mfGrayed    = 0x00000001
	mfDisabled  = 0x00000002
	mfChecked   = 0x00000008
	mfPopup     = 0x00000010
	mfSeparator = 0x00000800

	tpmRightButton = 0x0002
	tpmBottomAlign = 0x0020

	cmdToggleBroadcast = 1001
	cmdCopyLink        = 1002
	cmdToggleMute      = 1003
	cmdToggleDiscord   = 1004
	cmdToggleAutostart = 1005
	cmdOpenSettings    = 1006
	cmdQuit            = 1007
	cmdQualityBase     = 1100
	cmdMonitorBase     = 1200
)

type wndClassExW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type msgStruct struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      pointStruct
}

type pointStruct struct {
	X, Y int32
}

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
}

type iconInfoW struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type bitmapV5Header struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
	RedMask       uint32
	GreenMask     uint32
	BlueMask      uint32
	AlphaMask     uint32
	CSType        uint32
	Endpoints     [9]int32
	GammaRed      uint32
	GammaGreen    uint32
	GammaBlue     uint32
	Intent        uint32
	ProfileData   uint32
	ProfileSize   uint32
	Reserved      uint32
}

var (
	gdi32                   = syscall.NewLazyDLL("gdi32.dll")
	procGetModuleHandleW    = kernel32.NewProc("GetModuleHandleW")
	procRegisterClassExW    = user32.NewProc("RegisterClassExW")
	procCreateWindowExW     = user32.NewProc("CreateWindowExW")
	procDefWindowProcW      = user32.NewProc("DefWindowProcW")
	procDestroyWindow       = user32.NewProc("DestroyWindow")
	procPostQuitMessage     = user32.NewProc("PostQuitMessage")
	procPostMessageW        = user32.NewProc("PostMessageW")
	procGetMessageW         = user32.NewProc("GetMessageW")
	procTranslateMessage    = user32.NewProc("TranslateMessage")
	procDispatchMessageW    = user32.NewProc("DispatchMessageW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procGetCursorPos        = user32.NewProc("GetCursorPos")
	procCreateIconIndirect  = user32.NewProc("CreateIconIndirect")
	procDestroyIcon         = user32.NewProc("DestroyIcon")
	procShellNotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
	procCreateDIBSection    = gdi32.NewProc("CreateDIBSection")
	procCreateBitmap        = gdi32.NewProc("CreateBitmap")
	procDeleteObject        = gdi32.NewProc("DeleteObject")
)

// Tray manages the native Windows system tray icon, popup menu, and balloon notifications.
type Tray struct {
	ctrl        Controller
	settingsURL string

	mu       sync.Mutex
	hwnd     uintptr
	iconIdle uintptr
	iconLive uintptr
}

var activeTray *Tray

// NewTray initializes a Windows system tray controller.
func NewTray(ctrl Controller, settingsURL string) *Tray {
	return &Tray{
		ctrl:        ctrl,
		settingsURL: settingsURL,
	}
}

// Run runs the Win32 message loop on a locked OS thread until Quit is invoked.
func (t *Tray) Run() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	activeTray = t
	defer func() { activeTray = nil }()

	hInst, _, _ := procGetModuleHandleW.Call(0)
	className, _ := syscall.UTF16PtrFromString("QuickCastTrayWindowClass")

	wc := wndClassExW{
		Size:      uint32(unsafe.Sizeof(wndClassExW{})),
		WndProc:   syscall.NewCallback(trayWndProc),
		Instance:  hInst,
		ClassName: className,
	}
	_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)),
		0,
		0, 0, 0, 0,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %w", err)
	}

	t.mu.Lock()
	t.hwnd = hwnd
	t.iconIdle = createFluentTrayIcon(0x00, 0x78, 0xD4) // Microsoft Fluent Blue
	t.iconLive = createFluentTrayIcon(0xC4, 0x2B, 0x1C) // Live Red
	t.mu.Unlock()

	defer func() {
		t.removeIcon()
		if t.iconIdle != 0 {
			procDestroyIcon.Call(t.iconIdle)
		}
		if t.iconLive != 0 {
			procDestroyIcon.Call(t.iconLive)
		}
	}()

	t.addIcon()

	var m msgStruct
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

// Refresh updates the tray icon and tooltip from any goroutine.
func (t *Tray) Refresh() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmRefreshTray, 0, 0)
	}
}

// Notify shows a non-intrusive Windows tray notification.
func (t *Tray) Notify(title, body string, isErr bool) {
	t.mu.Lock()
	hwnd := t.hwnd
	icon := t.currentIconLocked()
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}

	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = nifIcon | nifInfo | nifTip
	nid.HIcon = icon
	copyUTF16(nid.SzTip[:], t.tooltipText())
	copyUTF16(nid.SzInfoTitle[:], title)
	copyUTF16(nid.SzInfo[:], body)
	if isErr {
		nid.DwInfoFlags = niifError
	} else {
		nid.DwInfoFlags = niifInfo
	}
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

// Close posts WM_DESTROY to exit the Win32 message loop cleanly.
func (t *Tray) Close() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd != 0 {
		procPostMessageW.Call(hwnd, wmDestroy, 0, 0)
	}
}

func (t *Tray) currentIconLocked() uintptr {
	if t.ctrl.StatusSnapshot().Live && t.iconLive != 0 {
		return t.iconLive
	}
	return t.iconIdle
}

func (t *Tray) tooltipText() string {
	st := t.ctrl.StatusSnapshot()
	if st.Live {
		return fmt.Sprintf("QuickCast — AO VIVO (%s · %d assistindo)", st.FormattedCode, st.ViewerCount)
	}
	return "QuickCast — Pronto (clique duplo para transmitir)"
}

func (t *Tray) addIcon() {
	t.mu.Lock()
	hwnd := t.hwnd
	icon := t.currentIconLocked()
	t.mu.Unlock()

	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = nifMessage | nifIcon | nifTip
	nid.UCallbackMessage = wmTrayCallback
	nid.HIcon = icon
	copyUTF16(nid.SzTip[:], t.tooltipText())
	procShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) updateIcon() {
	t.mu.Lock()
	hwnd := t.hwnd
	icon := t.currentIconLocked()
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}

	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	nid.UFlags = nifIcon | nifTip
	nid.HIcon = icon
	copyUTF16(nid.SzTip[:], t.tooltipText())
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) removeIcon() {
	t.mu.Lock()
	hwnd := t.hwnd
	t.mu.Unlock()
	if hwnd == 0 {
		return
	}
	var nid notifyIconDataW
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	nid.HWnd = hwnd
	nid.UID = 1
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
}

func (t *Tray) showContextMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	cfg := t.ctrl.GetConfig()
	st := t.ctrl.StatusSnapshot()

	if st.Live {
		header := fmt.Sprintf("AO VIVO · %s (%d assistindo)", st.FormattedCode, st.ViewerCount)
		appendMenu(menu, mfString|mfDisabled|mfGrayed, 0, header)
		if st.AudioStatus.DiscordExcluded {
			appendMenu(menu, mfString|mfDisabled|mfGrayed, 0, fmt.Sprintf("Áudio: %s excluído", st.AudioStatus.ExcludedProcess))
		}
		appendMenu(menu, mfSeparator, 0, "")
		appendMenu(menu, mfString, cmdToggleBroadcast, "Encerrar transmissão")
		appendMenu(menu, mfString, cmdCopyLink, "Copiar link encurtado")
		if st.Muted {
			appendMenu(menu, mfString, cmdToggleMute, "Ativar áudio")
		} else {
			appendMenu(menu, mfString, cmdToggleMute, "Silenciar áudio")
		}
	} else {
		appendMenu(menu, mfString|mfDisabled|mfGrayed, 0, "QuickCast — Pronto")
		appendMenu(menu, mfSeparator, 0, "")
		appendMenu(menu, mfString, cmdToggleBroadcast, "Iniciar transmissão")
	}

	appendMenu(menu, mfSeparator, 0, "")

	// Monitor submenu
	monMenu, _, _ := procCreatePopupMenu.Call()
	if monMenu != 0 {
		monitors := t.ctrl.ListMonitors()
		for _, m := range monitors {
			flags := uintptr(mfString)
			if m.Index == cfg.MonitorIndex {
				flags |= mfChecked
			}
			appendMenu(monMenu, flags, uintptr(cmdMonitorBase+m.Index), m.Label())
		}
		appendMenu(menu, mfPopup, monMenu, "Monitor")
	}

	// Quality submenu
	qualMenu, _, _ := procCreatePopupMenu.Call()
	if qualMenu != 0 {
		presets := []struct {
			id, label string
		}{
			{"1080p30", "Full HD (1080p · 30 fps)"},
			{"1080p60", "Alta fluidez (1080p · 60 fps)"},
			{"720p30", "Economia (720p · 30 fps)"},
		}
		for i, p := range presets {
			flags := uintptr(mfString)
			if cfg.Quality == p.id {
				flags |= mfChecked
			}
			appendMenu(qualMenu, flags, uintptr(cmdQualityBase+i), p.label)
		}
		appendMenu(menu, mfPopup, qualMenu, "Qualidade")
	}

	discordFlags := uintptr(mfString)
	if cfg.ExcludeDiscord {
		discordFlags |= mfChecked
	}
	appendMenu(menu, discordFlags, cmdToggleDiscord, "Ignorar áudio do Discord")

	autoFlags := uintptr(mfString)
	if cfg.StartWithWindows {
		autoFlags |= mfChecked
	}
	appendMenu(menu, autoFlags, cmdToggleAutostart, "Iniciar com o Windows")

	appendMenu(menu, mfSeparator, 0, "")
	appendMenu(menu, mfString, cmdOpenSettings, "Configurações...")
	appendMenu(menu, mfString, cmdQuit, "Sair")

	var pt pointStruct
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(t.hwnd)
	procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmBottomAlign,
		uintptr(pt.X),
		uintptr(pt.Y),
		0,
		t.hwnd,
		0,
	)
}

func (t *Tray) handleCommand(id int) {
	switch {
	case id == cmdToggleBroadcast:
		go t.toggleBroadcast()
	case id == cmdCopyLink:
		if err := t.ctrl.CopyLink(); err == nil {
			t.Notify("QuickCast", "Link encurtado copiado para a área de transferência.", false)
		}
	case id == cmdToggleMute:
		t.ctrl.ToggleMute()
		t.updateIcon()
	case id == cmdToggleDiscord:
		cfg := t.ctrl.GetConfig()
		cfg.ExcludeDiscord = !cfg.ExcludeDiscord
		_ = t.ctrl.SaveConfig(cfg)
	case id == cmdToggleAutostart:
		cfg := t.ctrl.GetConfig()
		cfg.StartWithWindows = !cfg.StartWithWindows
		_ = t.ctrl.SaveConfig(cfg)
	case id == cmdOpenSettings:
		if t.settingsURL != "" {
			OpenURL(t.settingsURL)
		}
	case id == cmdQuit:
		t.ctrl.Quit()
	case id >= cmdQualityBase && id < cmdQualityBase+3:
		qualities := []string{"1080p30", "1080p60", "720p30"}
		cfg := t.ctrl.GetConfig()
		cfg.Quality = qualities[id-cmdQualityBase]
		_ = t.ctrl.SaveConfig(cfg)
	case id >= cmdMonitorBase && id < cmdMonitorBase+32:
		cfg := t.ctrl.GetConfig()
		cfg.MonitorIndex = id - cmdMonitorBase
		_ = t.ctrl.SaveConfig(cfg)
	}
}

func (t *Tray) toggleBroadcast() {
	if t.ctrl.StatusSnapshot().Live {
		t.ctrl.StopBroadcast()
		t.Refresh()
		t.Notify("QuickCast", "Transmissão encerrada.", false)
		return
	}
	cfg := t.ctrl.GetConfig()
	if cfg.ServerURL == "" {
		t.Notify("QuickCast", "Configure o endereço do seu servidor QuickCast primeiro.", false)
		if t.settingsURL != "" {
			OpenURL(t.settingsURL)
		}
		return
	}
	if err := t.ctrl.StartBroadcast(); err != nil {
		t.Notify("QuickCast — Erro", err.Error(), true)
		return
	}
	st := t.ctrl.StatusSnapshot()
	t.Refresh()
	t.Notify("QuickCast — Ao vivo", fmt.Sprintf("Código %s · Link copiado: %s", st.FormattedCode, st.ShortURL), false)
}

func trayWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	t := activeTray
	switch msg {
	case wmTrayCallback:
		if t != nil {
			switch uint32(lParam) {
			case wmRButtonUp:
				t.showContextMenu()
			case wmLButtonDblClk:
				go t.toggleBroadcast()
			}
		}
		return 0
	case wmRefreshTray:
		if t != nil {
			t.updateIcon()
		}
		return 0
	case wmCommand:
		if t != nil {
			t.handleCommand(int(wParam & 0xFFFF))
		}
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return ret
}

func appendMenu(menu, flags, id uintptr, text string) {
	var ptr uintptr
	if text != "" {
		p, _ := syscall.UTF16PtrFromString(text)
		ptr = uintptr(unsafe.Pointer(p))
	}
	procAppendMenuW.Call(menu, flags, id, ptr)
}

func copyUTF16(dst []uint16, s string) {
	u := utf16.Encode([]rune(s))
	if len(u) >= len(dst) {
		u = u[:len(dst)-1]
	}
	copy(dst, u)
	dst[len(u)] = 0
}

// createFluentTrayIcon builds a crisp 32x32 ARGB Fluent-style monitor icon in memory.
func createFluentTrayIcon(r, g, b byte) uintptr {
	const size = 32
	var hdr bitmapV5Header
	hdr.Size = uint32(unsafe.Sizeof(hdr))
	hdr.Width = size
	hdr.Height = -size
	hdr.Planes = 1
	hdr.BitCount = 32
	hdr.Compression = 3 // BI_BITFIELDS
	hdr.RedMask = 0x00FF0000
	hdr.GreenMask = 0x0000FF00
	hdr.BlueMask = 0x000000FF
	hdr.AlphaMask = 0xFF000000

	var bits unsafe.Pointer
	hColor, _, _ := procCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&hdr)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hColor == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(hColor)

	pixels := unsafe.Slice((*uint32)(bits), size*size)
	bg := (uint32(0xFF) << 24) | (uint32(r) << 16) | (uint32(g) << 8) | uint32(b)
	white := uint32(0xFFFFFFFF)

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			// Rounded Fluent square badge (radius 7)
			dx := 0
			dy := 0
			if x < 7 {
				dx = 7 - x
			} else if x > size-8 {
				dx = x - (size - 8)
			}
			if y < 7 {
				dy = 7 - y
			} else if y > size-8 {
				dy = y - (size - 8)
			}
			if dx*dx+dy*dy > 49 {
				pixels[y*size+x] = 0
				continue
			}

			// Minimal white screen outline + stand inside the Fluent badge.
			inFrame := x >= 6 && x <= 25 && y >= 7 && y <= 20
			onBorder := inFrame && (x <= 7 || x >= 24 || y <= 8 || y >= 19)
			onStand := (x >= 15 && x <= 16 && y >= 21 && y <= 24) || (x >= 11 && x <= 20 && y >= 24 && y <= 25)
			if onBorder || onStand {
				pixels[y*size+x] = white
			} else {
				pixels[y*size+x] = bg
			}
		}
	}

	hMask, _, _ := procCreateBitmap.Call(size, size, 1, 1, 0)
	if hMask == 0 {
		return 0
	}
	defer procDeleteObject.Call(hMask)

	ii := iconInfoW{
		FIcon:    1,
		HbmMask:  hMask,
		HbmColor: hColor,
	}
	hIcon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return hIcon
}
