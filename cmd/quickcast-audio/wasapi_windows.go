package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	iidUnknown           = windows.GUID{Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidAgileObject       = windows.GUID{Data1: 0x94ea2b94, Data2: 0xe9cc, Data3: 0x49e0, Data4: [8]byte{0xc0, 0xff, 0xee, 0x64, 0xca, 0x8f, 0x5b, 0x90}}
	iidCompletionHandler = windows.GUID{Data1: 0x41D949AB, Data2: 0x9862, Data3: 0x444A, Data4: [8]byte{0x80, 0xF6, 0xC2, 0x61, 0x33, 0x4D, 0xA5, 0xEB}}
	iidAudioClient       = windows.GUID{Data1: 0x1CB9AD4C, Data2: 0xDBFA, Data3: 0x4c32, Data4: [8]byte{0xB1, 0x78, 0xC2, 0xF5, 0x68, 0xA7, 0x03, 0xB2}}
	iidAudioCapture      = windows.GUID{Data1: 0xC8ADBD64, Data2: 0xE71E, Data3: 0x48a0, Data4: [8]byte{0xA4, 0xDE, 0x18, 0x5C, 0x39, 0x5C, 0xD3, 0x17}}

	procActivateAudio = windows.NewLazySystemDLL("mmdevapi.dll").NewProc("ActivateAudioInterfaceAsync")
)

// comObject is any COM interface pointer; methods are called by vtable index.
type comObject struct {
	vtbl *[16]uintptr
}

// call keeps pointers converted in its argument list alive and off the stack.
//
//go:uintptrescapes
func (o *comObject) call(method int, args ...uintptr) error {
	hr, _, _ := syscall.SyscallN(o.vtbl[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return hresult(hr)
}

func (o *comObject) release() {
	if o != nil {
		_ = o.call(2)
	}
}

func hresult(hr uintptr) error {
	if int32(hr) < 0 {
		return windows.Errno(uint32(hr))
	}
	return nil
}

// Vtable indexes of the methods in use.
const (
	opGetActivateResult = 3

	clientInitialize     = 3
	clientStart          = 10
	clientStop           = 11
	clientSetEventHandle = 13
	clientGetService     = 14

	captureGetBuffer         = 3
	captureReleaseBuffer     = 4
	captureGetNextPacketSize = 5
)

// completionHandler implements IActivateAudioInterfaceCompletionHandler.
type completionHandler struct {
	vtbl *[4]uintptr
	done chan struct{}
}

var (
	// Windows holds references we cannot see, so handlers are never collected.
	// There is one tiny object per capture start.
	handlers sync.Map // uintptr -> *completionHandler

	handlerVtbl = sync.OnceValue(func() *[4]uintptr {
		const eNoInterface = 0x80004002
		return &[4]uintptr{
			syscall.NewCallback(func(this uintptr, iid *windows.GUID, out *uintptr) uintptr {
				if *iid == iidUnknown || *iid == iidAgileObject || *iid == iidCompletionHandler {
					*out = this
					return 0
				}
				*out = 0
				return eNoInterface
			}),
			syscall.NewCallback(func(uintptr) uintptr { return 1 }), // AddRef
			syscall.NewCallback(func(uintptr) uintptr { return 1 }), // Release
			syscall.NewCallback(func(this, _ uintptr) uintptr {
				if h, ok := handlers.Load(this); ok {
					select {
					case h.(*completionHandler).done <- struct{}{}:
					default:
					}
				}
				return 0
			}),
		}
	})
)

type loopbackParams struct {
	activationType uint32 // 1 = AUDIOCLIENT_ACTIVATION_TYPE_PROCESS_LOOPBACK
	pid            uint32
	mode           uint32 // 1 = PROCESS_LOOPBACK_MODE_EXCLUDE_TARGET_PROCESS_TREE
}

// propVariantBlob is a PROPVARIANT holding a VT_BLOB (64-bit layout).
type propVariantBlob struct {
	vt       uint16
	reserved [3]uint16
	size     uint32
	data     *loopbackParams
}

type waveFormat struct {
	tag, channels               uint16
	samplesPerSec, bytesPerSec  uint32
	blockAlign, bits, extraSize uint16
}

func activateExcluding(pid uint32) (*comObject, error) {
	path, err := windows.UTF16PtrFromString(`VAD\Process_Loopback`)
	if err != nil {
		return nil, err
	}
	params := &loopbackParams{activationType: 1, pid: pid, mode: 1}
	variant := &propVariantBlob{vt: 65, size: uint32(unsafe.Sizeof(*params)), data: params}

	handler := &completionHandler{vtbl: handlerVtbl(), done: make(chan struct{}, 1)}
	handlers.Store(uintptr(unsafe.Pointer(handler)), handler)

	var op *comObject
	hr, _, _ := procActivateAudio.Call(
		uintptr(unsafe.Pointer(path)),
		uintptr(unsafe.Pointer(&iidAudioClient)),
		uintptr(unsafe.Pointer(variant)),
		uintptr(unsafe.Pointer(handler)),
		uintptr(unsafe.Pointer(&op)),
	)
	if err := hresult(hr); err != nil {
		return nil, fmt.Errorf("ActivateAudioInterfaceAsync: %w", err)
	}
	defer op.release()

	select {
	case <-handler.done:
	case <-time.After(10 * time.Second):
		return nil, errors.New("o Windows não respondeu ao pedido de captura de áudio")
	}
	runtime.KeepAlive(variant)

	var activation int32
	var client *comObject
	if err := op.call(opGetActivateResult, uintptr(unsafe.Pointer(&activation)), uintptr(unsafe.Pointer(&client))); err != nil {
		return nil, fmt.Errorf("GetActivateResult: %w", err)
	}
	if err := hresult(uintptr(uint32(activation))); err != nil {
		return nil, fmt.Errorf("ativar captura: %w", err)
	}
	return client, nil
}

// captureExcluding records everything but the process tree of pid until stop
// returns true.
func captureExcluding(pid uint32, onPCM func([]byte), stop func() bool) error {
	client, err := activateExcluding(pid)
	if err != nil {
		return err
	}
	defer client.release()

	const (
		shared        = 0
		flagLoopback  = 0x00020000
		flagEvent     = 0x00040000
		flagConvert   = 0x80000000
		bufferHns     = 200000 // 20 ms in 100 ns units
		bufferSilent  = 2
		waitTimeoutMs = 200
	)
	format := &waveFormat{
		tag: 1, channels: channels, samplesPerSec: sampleRate, bytesPerSec: sampleRate * frameBytes,
		blockAlign: frameBytes, bits: 16,
	}
	if err := client.call(clientInitialize, shared, flagLoopback|flagEvent|flagConvert, bufferHns, 0,
		uintptr(unsafe.Pointer(format)), 0); err != nil {
		return fmt.Errorf("IAudioClient.Initialize: %w", err)
	}

	event, err := windows.CreateEvent(nil, 0, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	if err := client.call(clientSetEventHandle, uintptr(event)); err != nil {
		return fmt.Errorf("IAudioClient.SetEventHandle: %w", err)
	}

	var reader *comObject
	if err := client.call(clientGetService, uintptr(unsafe.Pointer(&iidAudioCapture)), uintptr(unsafe.Pointer(&reader))); err != nil {
		return fmt.Errorf("IAudioClient.GetService: %w", err)
	}
	defer reader.release()

	if err := client.call(clientStart); err != nil {
		return fmt.Errorf("IAudioClient.Start: %w", err)
	}
	defer func() { _ = client.call(clientStop) }()

	for !stop() {
		if _, err := windows.WaitForSingleObject(event, waitTimeoutMs); err != nil {
			return err
		}
		for {
			var packet uint32
			if err := reader.call(captureGetNextPacketSize, uintptr(unsafe.Pointer(&packet))); err != nil {
				return fmt.Errorf("IAudioCaptureClient.GetNextPacketSize: %w", err)
			}
			if packet == 0 {
				break
			}
			var data *byte
			var frames, flags uint32
			if err := reader.call(captureGetBuffer, uintptr(unsafe.Pointer(&data)), uintptr(unsafe.Pointer(&frames)),
				uintptr(unsafe.Pointer(&flags)), 0, 0); err != nil {
				return fmt.Errorf("IAudioCaptureClient.GetBuffer: %w", err)
			}
			if frames > 0 {
				pcm := make([]byte, int(frames)*frameBytes)
				if flags&bufferSilent == 0 && data != nil {
					copy(pcm, unsafe.Slice(data, len(pcm)))
				}
				onPCM(pcm)
			}
			if err := reader.call(captureReleaseBuffer, uintptr(frames)); err != nil {
				return fmt.Errorf("IAudioCaptureClient.ReleaseBuffer: %w", err)
			}
		}
	}
	return nil
}
