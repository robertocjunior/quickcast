package main

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const (
	gameHz = 440
	callHz = 1000
)

// writeTone creates an 8 second, very quiet stereo WAV file.
func writeTone(t *testing.T, path string, hz float64) {
	t.Helper()
	const frames = sampleRate * 8
	le := binary.LittleEndian
	b := []byte("RIFF")
	b = le.AppendUint32(b, 36+frames*frameBytes)
	b = append(b, "WAVEfmt "...)
	b = le.AppendUint32(b, 16)
	b = le.AppendUint16(b, 1)
	b = le.AppendUint16(b, channels)
	b = le.AppendUint32(b, sampleRate)
	b = le.AppendUint32(b, sampleRate*frameBytes)
	b = le.AppendUint16(b, frameBytes)
	b = le.AppendUint16(b, 16)
	b = append(b, "data"...)
	b = le.AppendUint32(b, frames*frameBytes)
	for i := range frames {
		v := uint16(int16(200 * math.Sin(2*math.Pi*hz*float64(i)/sampleRate)))
		b = le.AppendUint16(le.AppendUint16(b, v), v)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// toneLevel measures the amplitude of hz in the left channel.
func toneLevel(pcm []byte, hz float64) float64 {
	n := len(pcm) / frameBytes
	var re, im float64
	for i := range n {
		v := float64(int16(binary.LittleEndian.Uint16(pcm[i*frameBytes:])))
		a := 2 * math.Pi * hz * float64(i) / sampleRate
		re += v * math.Cos(a)
		im += v * math.Sin(a)
	}
	return 2 * math.Hypot(re, im) / float64(max(n, 1))
}

// TestLiveCapture plays two quiet tones through real processes. The "call" one
// comes from a child started after the capture, as Discord does. It needs an
// audio device, so it only runs with QUICKCAST_LIVE=1.
func TestLiveCapture(t *testing.T) {
	if os.Getenv("QUICKCAST_LIVE") == "" {
		t.Skip("set QUICKCAST_LIVE=1 to play and capture real audio")
	}
	if err := checkSupported(); err != nil {
		t.Skip(err)
	}

	dir := t.TempDir()
	game, call, fake := filepath.Join(dir, "game.wav"), filepath.Join(dir, "call.wav"), filepath.Join(dir, "fakecall.exe")
	writeTone(t, game, gameHz)
	writeTone(t, call, callHz)
	shell, err := os.ReadFile(os.Getenv("ComSpec"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fake, shell, 0o700); err != nil {
		t.Fatal(err)
	}
	play := func(wav string) string { return "(New-Object Media.SoundPlayer '" + wav + "').PlaySync()" }

	for name, tc := range map[string]struct {
		exclude  string
		wantCall bool
	}{
		"excluded":    {"fakecall.exe", false},
		"not running": {"missing.exe", true},
	} {
		t.Run(name, func(t *testing.T) {
			callCmd := exec.Command(fake, "/c", "ping -n 3 127.0.0.1 >nul & powershell -NoProfile -Command "+play(call))
			gameCmd := exec.Command("powershell", "-NoProfile", "-Command", play(game))
			for _, cmd := range []*exec.Cmd{callCmd, gameCmd} {
				if err := cmd.Start(); err != nil {
					t.Fatal(err)
				}
				defer func() { _ = cmd.Wait() }()
			}

			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			var pcm []byte
			if err := capture(ctx, []string{tc.exclude}, func(b []byte) { pcm = append(pcm, b...) }, func(string) {}); err != nil {
				t.Fatal(err)
			}

			var gotGame, gotCall float64
			const second = sampleRate * frameBytes
			for len(pcm) >= second {
				gotGame = max(gotGame, toneLevel(pcm[:second], gameHz))
				gotCall = max(gotCall, toneLevel(pcm[:second], callHz))
				pcm = pcm[second:]
			}
			t.Logf("game tone %.1f, call tone %.1f", gotGame, gotCall)
			if gotGame < 20 {
				t.Error("game audio was not captured")
			}
			if (gotCall > 5) != tc.wantCall {
				t.Errorf("call audio captured = %v, want %v", gotCall > 5, tc.wantCall)
			}
		})
	}
}
