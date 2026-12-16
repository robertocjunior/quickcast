//go:build windows

package capture

/*
#cgo windows LDFLAGS: -Wl,-Bstatic -lopus -lwinpthread -Wl,-Bdynamic -lole32 -lmmdevapi -luuid -lm
#include "audio_wasapi_windows.h"
*/
import "C"

import (
	"context"
	"runtime"
	"sync/atomic"
	"time"
	"unsafe"
)

const opusFrameDuration = 20 * time.Millisecond

// AudioCapturer streams system audio via Windows WASAPI Process Loopback,
// automatically excluding configured processes (e.g. Discord.exe).
type AudioCapturer struct {
	excludeEnabled   bool
	excludeProcesses []string
	muted            atomic.Bool
	onStatus         func(AudioStatus)
}

// NewAudioCapturer creates a WASAPI audio capturer with optional Discord process-tree exclusion.
func NewAudioCapturer(excludeEnabled bool, excludeProcesses []string, onStatus func(AudioStatus)) *AudioCapturer {
	return &AudioCapturer{
		excludeEnabled:   excludeEnabled,
		excludeProcesses: append([]string(nil), excludeProcesses...),
		onStatus:         onStatus,
	}
}

// SetMuted mutes or unmutes the outbound audio stream without stopping capture.
func (a *AudioCapturer) SetMuted(m bool) {
	a.muted.Store(m)
}

// IsMuted reports whether outbound audio is currently muted.
func (a *AudioCapturer) IsMuted() bool {
	return a.muted.Load()
}

// Run captures system audio and emits 20ms Opus frames until ctx is cancelled.
// It monitors target processes (e.g. Discord.exe) every 2.5 seconds and
// seamlessly re-initializes WASAPI loopback whenever Discord starts, stops,
// or changes root PID.
func (a *AudioCapturer) Run(ctx context.Context, onPacket func(data []byte, dur time.Duration)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	opusBuf := make([]byte, 4000)

	for ctx.Err() == nil {
		var targetPID uint32
		var targetName string
		if a.excludeEnabled {
			targetPID, targetName = FindRootProcessPID(a.excludeProcesses)
		}

		var usedProcLoopback C.int
		wasapi := C.qc_wasapi_open(C.uint32_t(targetPID), &usedProcLoopback)
		if wasapi == nil {
			a.emitStatus(AudioStatus{
				Active:         false,
				FallbackReason: "WASAPI unavailable",
			})
			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Second):
				continue
			}
		}

		a.emitStatus(AudioStatus{
			Active:          true,
			DiscordExcluded: usedProcLoopback != 0,
			ExcludedProcess: targetName,
			ExcludedPID:     targetPID,
		})

		lastPIDCheck := time.Now()
		for ctx.Err() == nil {
			if a.excludeEnabled && time.Since(lastPIDCheck) >= 2500*time.Millisecond {
				lastPIDCheck = time.Now()
				curPID, _ := FindRootProcessPID(a.excludeProcesses)
				if curPID != targetPID {
					// Discord launched, exited, or restarted -> seamlessly rebind loopback.
					break
				}
			}

			mutedFlag := C.int(0)
			if a.muted.Load() {
				mutedFlag = 1
			}
			var outLen C.int
			rc := C.qc_wasapi_read_opus_20ms(
				wasapi,
				mutedFlag,
				(*C.uint8_t)(unsafe.Pointer(&opusBuf[0])),
				C.int(len(opusBuf)),
				&outLen,
			)
			if rc == C.QC_AUDIO_REINIT {
				break
			}
			if rc == C.QC_AUDIO_OK && outLen > 0 {
				pkt := make([]byte, int(outLen))
				copy(pkt, opusBuf[:int(outLen)])
				onPacket(pkt, opusFrameDuration)
			}
		}

		C.qc_wasapi_close(wasapi)
	}
}

func (a *AudioCapturer) emitStatus(st AudioStatus) {
	if a.onStatus != nil {
		a.onStatus(st)
	}
}
