package capture

import "fmt"

// MonitorInfo describes an attached display monitor.
type MonitorInfo struct {
	Index   int    `json:"index"`
	Name    string `json:"name"`
	Left    int    `json:"left"`
	Top     int    `json:"top"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Primary bool   `json:"primary"`
}

// Label returns a human-readable display label for menus and UI.
func (m MonitorInfo) Label() string {
	suffix := ""
	if m.Primary {
		suffix = " (Principal)"
	}
	return fmt.Sprintf("Monitor %d — %dx%d%s", m.Index+1, m.Width, m.Height, suffix)
}

// QualitySpec defines target resolution, FPS, and bitrate for screen encoding.
type QualitySpec struct {
	MaxWidth    int
	MaxHeight   int
	FPS         int
	BitrateKbps int
}

// PresetSpec maps a quality string ("1080p30", "1080p60", "720p30") to encoder settings.
func PresetSpec(quality string) QualitySpec {
	switch quality {
	case "1080p60":
		return QualitySpec{MaxWidth: 1920, MaxHeight: 1080, FPS: 60, BitrateKbps: 6000}
	case "720p30":
		return QualitySpec{MaxWidth: 1280, MaxHeight: 720, FPS: 30, BitrateKbps: 2200}
	default:
		return QualitySpec{MaxWidth: 1920, MaxHeight: 1080, FPS: 30, BitrateKbps: 4000}
	}
}

// FitDimensions scales (srcW, srcH) to fit within (maxW, maxH) preserving aspect ratio
// and guaranteeing even dimensions required by I420 / H.264.
func FitDimensions(srcW, srcH, maxW, maxH int) (int, int) {
	if srcW <= 0 || srcH <= 0 {
		return 1280, 720
	}
	outW, outH := srcW, srcH
	if outW > maxW || outH > maxH {
		scaleW := float64(maxW) / float64(srcW)
		scaleH := float64(maxH) / float64(srcH)
		scale := scaleW
		if scaleH < scale {
			scale = scaleH
		}
		outW = int(float64(srcW) * scale)
		outH = int(float64(srcH) * scale)
	}
	// Ensure even dimensions >= 64.
	outW &= ^1
	outH &= ^1
	if outW < 64 {
		outW = 64
	}
	if outH < 64 {
		outH = 64
	}
	return outW, outH
}

// AudioStatus describes the active WASAPI exclusion state.
type AudioStatus struct {
	Active          bool
	DiscordExcluded bool
	ExcludedProcess string
	ExcludedPID     uint32
	FallbackReason  string
}
