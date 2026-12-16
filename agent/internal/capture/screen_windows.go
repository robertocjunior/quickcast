//go:build windows

package capture

/*
#cgo windows LDFLAGS: -Wl,-Bstatic -lx264 -lwinpthread -Wl,-Bdynamic
#include "video_x264_windows.h"
*/
import "C"

import (
	"context"
	"fmt"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
	smCXScreen        = 0
	smCYScreen        = 1

	srcCopy      = 0x00CC0020
	captureBlt   = 0x40000000
	dibRGBColors = 0
	biRGB        = 0

	cursorShowing       = 0x00000001
	diNormal            = 0x0003
	monitorInfoFPrimary = 0x00000001
)

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type monitorInfoExW struct {
	Size    uint32
	Monitor rect
	Work    rect
	Flags   uint32
	Device  [32]uint16
}

type bitmapInfoHeader struct {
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
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [1]uint32
}

type cursorInfo struct {
	Size      uint32
	Flags     uint32
	Cursor    uintptr
	ScreenPos point
}

type iconInfo struct {
	Icon     int32
	XHotspot uint32
	YHotspot uint32
	Mask     uintptr
	Color    uintptr
}

var (
	user32                        = syscall.NewLazyDLL("user32.dll")
	gdi32                         = syscall.NewLazyDLL("gdi32.dll")
	procSetProcessDpiAwarenessCtx = user32.NewProc("SetProcessDpiAwarenessContext")
	procEnumDisplayMonitors       = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW           = user32.NewProc("GetMonitorInfoW")
	procGetDC                     = user32.NewProc("GetDC")
	procReleaseDC                 = user32.NewProc("ReleaseDC")
	procGetSystemMetrics          = user32.NewProc("GetSystemMetrics")
	procGetCursorInfo             = user32.NewProc("GetCursorInfo")
	procGetIconInfo               = user32.NewProc("GetIconInfo")
	procDrawIconEx                = user32.NewProc("DrawIconEx")
	procCreateCompatibleDC        = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC                  = gdi32.NewProc("DeleteDC")
	procCreateDIBSection          = gdi32.NewProc("CreateDIBSection")
	procSelectObject              = gdi32.NewProc("SelectObject")
	procDeleteObject              = gdi32.NewProc("DeleteObject")
	procBitBlt                    = gdi32.NewProc("BitBlt")
)

// InitDPIAwareness enables Per-Monitor DPI Awareness v2 so high-DPI Windows
// displays capture at true native pixel resolution.
func InitDPIAwareness() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (DPI_AWARENESS_CONTEXT)-4
	const perMonitorAwareV2 = ^uintptr(3)
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		_, _, _ = procSetProcessDpiAwarenessCtx.Call(perMonitorAwareV2)
	}
}

// EnumMonitors returns all active display monitors attached to the system.
func EnumMonitors() []MonitorInfo {
	var monitors []MonitorInfo

	cb := syscall.NewCallback(func(hMon uintptr, _ uintptr, _ uintptr, _ uintptr) uintptr {
		var mi monitorInfoExW
		mi.Size = uint32(unsafe.Sizeof(mi))
		r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
		if r != 0 {
			w := int(mi.Monitor.Right - mi.Monitor.Left)
			h := int(mi.Monitor.Bottom - mi.Monitor.Top)
			if w > 0 && h > 0 {
				monitors = append(monitors, MonitorInfo{
					Index:   len(monitors),
					Name:    syscall.UTF16ToString(mi.Device[:]),
					Left:    int(mi.Monitor.Left),
					Top:     int(mi.Monitor.Top),
					Width:   w,
					Height:  h,
					Primary: (mi.Flags & monitorInfoFPrimary) != 0,
				})
			}
		}
		return 1
	})

	_, _, _ = procEnumDisplayMonitors.Call(0, 0, cb, 0)

	if len(monitors) == 0 {
		w, _, _ := procGetSystemMetrics.Call(smCXScreen)
		h, _, _ := procGetSystemMetrics.Call(smCYScreen)
		if w == 0 {
			w = 1920
		}
		if h == 0 {
			h = 1080
		}
		monitors = append(monitors, MonitorInfo{
			Index:   0,
			Name:    "DISPLAY1",
			Width:   int(w),
			Height:  int(h),
			Primary: true,
		})
	}
	return monitors
}

// ScreenCapturer captures a Windows monitor and emits Annex-B H.264 frames.
type ScreenCapturer struct {
	monitor     MonitorInfo
	quality     QualitySpec
	keyframeReq atomic.Bool
}

// NewScreenCapturer prepares a capturer for the requested monitor index and quality preset.
func NewScreenCapturer(monitorIndex int, quality string) *ScreenCapturer {
	monitors := EnumMonitors()
	mon := monitors[0]
	if monitorIndex >= 0 && monitorIndex < len(monitors) {
		mon = monitors[monitorIndex]
	}
	return &ScreenCapturer{
		monitor: mon,
		quality: PresetSpec(quality),
	}
}

// Monitor returns the resolved monitor being captured.
func (s *ScreenCapturer) Monitor() MonitorInfo {
	return s.monitor
}

// RequestKeyframe forces the next encoded frame to be an IDR keyframe with SPS/PPS.
func (s *ScreenCapturer) RequestKeyframe() {
	s.keyframeReq.Store(true)
}

// Run captures frames at the configured FPS until ctx is cancelled.
func (s *ScreenCapturer) Run(ctx context.Context, onFrame func(data []byte, dur time.Duration)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	srcW := s.monitor.Width
	srcH := s.monitor.Height
	outW, outH := FitDimensions(srcW, srcH, s.quality.MaxWidth, s.quality.MaxHeight)

	enc := C.qc_x264_open(C.int(outW), C.int(outH), C.int(s.quality.FPS), C.int(s.quality.BitrateKbps))
	if enc == nil {
		return fmt.Errorf("failed to initialize x264 encoder (%dx%d@%dfps)", outW, outH, s.quality.FPS)
	}
	defer C.qc_x264_close(enc)

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return fmt.Errorf("GetDC(NULL) failed")
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return fmt.Errorf("CreateCompatibleDC failed")
	}
	defer procDeleteDC.Call(memDC)

	var bi bitmapInfo
	bi.Header.Size = uint32(unsafe.Sizeof(bi.Header))
	bi.Header.Width = int32(srcW)
	bi.Header.Height = -int32(srcH) // top-down DIB
	bi.Header.Planes = 1
	bi.Header.BitCount = 32
	bi.Header.Compression = biRGB

	var dibBits unsafe.Pointer
	hBitmap, _, _ := procCreateDIBSection.Call(
		memDC,
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&dibBits)),
		0,
		0,
	)
	if hBitmap == 0 || dibBits == nil {
		return fmt.Errorf("CreateDIBSection failed")
	}
	defer procDeleteObject.Call(hBitmap)

	oldObj, _, _ := procSelectObject.Call(memDC, hBitmap)
	defer procSelectObject.Call(memDC, oldObj)

	frameInterval := time.Second / time.Duration(s.quality.FPS)
	ticker := time.NewTicker(frameInterval)
	defer ticker.Stop()

	// Emit an initial keyframe right away.
	s.keyframeReq.Store(true)

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			r, _, _ := procBitBlt.Call(
				memDC,
				0, 0,
				uintptr(srcW), uintptr(srcH),
				screenDC,
				uintptr(s.monitor.Left), uintptr(s.monitor.Top),
				srcCopy|captureBlt,
			)
			if r == 0 {
				continue
			}

			drawCursor(memDC, s.monitor.Left, s.monitor.Top)

			forceKey := C.int(0)
			if s.keyframeReq.Swap(false) {
				forceKey = 1
			}

			var outPtr *C.uint8_t
			var outLen C.int
			if C.qc_x264_encode_bgra(
				enc,
				(*C.uint8_t)(dibBits),
				C.int(srcW),
				C.int(srcH),
				forceKey,
				&outPtr,
				&outLen,
			) == 0 && outPtr != nil && outLen > 0 {
				frame := C.GoBytes(unsafe.Pointer(outPtr), outLen)
				onFrame(frame, frameInterval)
			}
		}
	}
}

func drawCursor(memDC uintptr, monLeft, monTop int) {
	var ci cursorInfo
	ci.Size = uint32(unsafe.Sizeof(ci))
	r, _, _ := procGetCursorInfo.Call(uintptr(unsafe.Pointer(&ci)))
	if r == 0 || (ci.Flags&cursorShowing) == 0 || ci.Cursor == 0 {
		return
	}

	x := int(ci.ScreenPos.X) - monLeft
	y := int(ci.ScreenPos.Y) - monTop

	var ii iconInfo
	if ir, _, _ := procGetIconInfo.Call(ci.Cursor, uintptr(unsafe.Pointer(&ii))); ir != 0 {
		x -= int(ii.XHotspot)
		y -= int(ii.YHotspot)
		if ii.Mask != 0 {
			procDeleteObject.Call(ii.Mask)
		}
		if ii.Color != 0 {
			procDeleteObject.Call(ii.Color)
		}
	}

	_, _, _ = procDrawIconEx.Call(
		memDC,
		uintptr(x),
		uintptr(y),
		ci.Cursor,
		0,
		0,
		0,
		0,
		diNormal,
	)
}
