//go:build !windows

package capture

import (
	"context"
	"errors"
	"sync/atomic"
	"time"
)

func InitDPIAwareness() {}

func EnumMonitors() []MonitorInfo {
	return []MonitorInfo{
		{Index: 0, Name: "DISPLAY1", Width: 1920, Height: 1080, Primary: true},
	}
}

func FindRootProcessPID(_ []string) (uint32, string) {
	return 0, ""
}

type ScreenCapturer struct {
	monitor MonitorInfo
	quality QualitySpec
}

func NewScreenCapturer(monitorIndex int, quality string) *ScreenCapturer {
	return &ScreenCapturer{
		monitor: EnumMonitors()[0],
		quality: PresetSpec(quality),
	}
}

func (s *ScreenCapturer) Monitor() MonitorInfo { return s.monitor }
func (s *ScreenCapturer) RequestKeyframe()     {}
func (s *ScreenCapturer) Run(_ context.Context, _ func([]byte, time.Duration)) error {
	return errors.New("screen capture is only supported on Windows")
}

type AudioCapturer struct {
	muted atomic.Bool
}

func NewAudioCapturer(_ bool, _ []string, _ func(AudioStatus)) *AudioCapturer {
	return &AudioCapturer{}
}

func (a *AudioCapturer) SetMuted(m bool) { a.muted.Store(m) }
func (a *AudioCapturer) IsMuted() bool   { return a.muted.Load() }
func (a *AudioCapturer) Run(ctx context.Context, _ func([]byte, time.Duration)) {
	<-ctx.Done()
}
