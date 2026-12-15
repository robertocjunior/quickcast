package room

import (
	"errors"
	"testing"
	"time"
)

func TestNormalizeAndFormatCode(t *testing.T) {
	tests := []struct {
		in   string
		want string
		ok   bool
	}{
		{"123456789", "123456789", true},
		{"123 456 789", "123456789", true},
		{"123-456-789", "123456789", true},
		{" 000-001-002 ", "000001002", true},
		{"12345678", "", false},
		{"1234567890", "", false},
		{"12345678a", "", false},
		{"", "", false},
	}

	for _, tc := range tests {
		got, ok := NormalizeCode(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("NormalizeCode(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}

	if got := FormatCode("042819305"); got != "042 819 305" {
		t.Fatalf("FormatCode = %q, want 042 819 305", got)
	}
}

func TestGenerateCodeLength(t *testing.T) {
	seen := make(map[string]struct{}, 100)
	for range 100 {
		code, err := GenerateCode()
		if err != nil {
			t.Fatalf("GenerateCode error: %v", err)
		}
		if _, ok := NormalizeCode(code); !ok {
			t.Fatalf("generated invalid code: %q", code)
		}
		seen[code] = struct{}{}
	}
	if len(seen) < 95 {
		t.Fatalf("unexpected low uniqueness: %d/100", len(seen))
	}
}

func TestManagerLifecycleAndLimits(t *testing.T) {
	m := NewManager(2, 2, 30*time.Second)

	code, token, _, err := m.CreateRoom()
	if err != nil {
		t.Fatalf("CreateRoom error: %v", err)
	}

	// Viewer cannot join before host is attached.
	v1 := NewPeer("v1", false)
	if _, _, err := m.AttachViewer(code, v1); !errors.Is(err, ErrHostNotReady) {
		t.Fatalf("expected ErrHostNotReady, got %v", err)
	}

	// Wrong host token rejected.
	host := NewPeer("host", true)
	if err := m.AttachHost(code, "wrong-token", host); !errors.Is(err, ErrInvalidHostToken) {
		t.Fatalf("expected ErrInvalidHostToken, got %v", err)
	}

	// Valid host attaches cleanly.
	if err := m.AttachHost(code, token, host); err != nil {
		t.Fatalf("AttachHost error: %v", err)
	}
	if err := m.AttachHost(code, token, NewPeer("host2", true)); !errors.Is(err, ErrHostAlreadyLive) {
		t.Fatalf("expected ErrHostAlreadyLive, got %v", err)
	}

	// Attach viewers up to limit (2).
	if h, count, err := m.AttachViewer(code, v1); err != nil || h != host || count != 1 {
		t.Fatalf("AttachViewer v1 unexpected result: h=%v count=%d err=%v", h, count, err)
	}
	v2 := NewPeer("v2", false)
	if _, count, err := m.AttachViewer(code, v2); err != nil || count != 2 {
		t.Fatalf("AttachViewer v2 unexpected result: count=%d err=%v", count, err)
	}
	v3 := NewPeer("v3", false)
	if _, _, err := m.AttachViewer(code, v3); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("expected ErrRoomFull, got %v", err)
	}

	// Detach viewer notifies host and decrements count.
	res := m.Detach(code, v1.ID, false)
	if res.HostEnded || res.Host != host || res.ViewerCount != 1 {
		t.Fatalf("unexpected viewer detach result: %+v", res)
	}

	// Detach host deletes room and returns remaining viewers.
	res = m.Detach(code, host.ID, true)
	if !res.HostEnded || len(res.Viewers) != 1 || res.Viewers[0].ID != v2.ID {
		t.Fatalf("unexpected host detach result: %+v", res)
	}
	if _, exists := m.Info(code); exists {
		t.Fatal("expected room to be removed after host detach")
	}
}

func TestManagerCleanupStale(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	m := NewManager(10, 4, 30*time.Second)
	m.now = func() time.Time { return now }

	code, _, _, err := m.CreateRoom()
	if err != nil {
		t.Fatalf("CreateRoom error: %v", err)
	}

	now = now.Add(31 * time.Second)
	if removed := m.CleanupStale(); removed != 1 {
		t.Fatalf("CleanupStale = %d, want 1", removed)
	}
	if _, exists := m.Info(code); exists {
		t.Fatal("expected stale room to be removed")
	}
}
