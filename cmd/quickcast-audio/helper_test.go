package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestValidOrigin(t *testing.T) {
	for origin, want := range map[string]bool{
		"https://cast.example.com":      true,
		"https://cast.example.com:8443": true,
		"http://localhost:8080":         true,
		"http://127.0.0.1:8080":         true,
		"http://cast.example.com":       false,
		"http://localhost.evil.com":     false,
		"https://a@b.com":               false,
		"null":                          false,
		"":                              false,
	} {
		if got := validOrigin(origin); got != want {
			t.Errorf("validOrigin(%q) = %v, want %v", origin, got, want)
		}
	}
}

func TestApproverRemembersAnswers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "origins.json")
	asked := 0
	ask := func(origin string) bool { asked++; return origin == "https://good.example" }

	a := newApprover(path, nil, ask)
	for range 2 {
		if !a.approve("https://good.example") || a.approve("https://bad.example") {
			t.Fatal("unexpected decision")
		}
	}
	if asked != 2 {
		t.Fatalf("asked %d times, want once per origin", asked)
	}

	reloaded := newApprover(path, []string{"https://Preset.example/"}, func(string) bool { return false })
	if !reloaded.approve("https://good.example") || !reloaded.approve("https://preset.example") {
		t.Fatal("saved or preset origin was not accepted")
	}
	if reloaded.approve("https://bad.example") {
		t.Fatal("denied origin must not be persisted as allowed")
	}
}

func TestFindRoot(t *testing.T) {
	names := []string{"Discord.exe", "Vesktop.exe"}
	procs := []process{
		{pid: 4, parent: 0, name: "System"},
		{pid: 10, parent: 4, name: "explorer.exe"},
		{pid: 20, parent: 10, name: "discord.exe"},
		{pid: 21, parent: 20, name: "Discord.exe"},
		{pid: 22, parent: 21, name: "Discord.exe"},
		{pid: 30, parent: 10, name: "Vesktop.exe"},
	}
	if root, ok := findRoot(procs, names); !ok || root.pid != 20 {
		t.Fatalf("got %+v, %v", root, ok)
	}
	if _, ok := findRoot(procs[:2], names); ok {
		t.Fatal("found an application that is not running")
	}
	// A PID cycle must not hang.
	loop := []process{{pid: 1, parent: 2, name: "Discord.exe"}, {pid: 2, parent: 1, name: "Discord.exe"}}
	if _, ok := findRoot(loop, names); !ok {
		t.Fatal("cycle not resolved")
	}
}

func dial(t *testing.T, url, origin string) (*websocket.Conn, error) {
	t.Helper()
	conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(url, "http")+"/audio", http.Header{"Origin": {origin}})
	if err == nil {
		t.Cleanup(func() { conn.Close() })
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	}
	return conn, err
}

func TestHelperStreamsOnlyToApprovedOrigins(t *testing.T) {
	stopped := make(chan struct{}, 1)
	fake := func(ctx context.Context, _ []string, onPCM func([]byte), onTarget func(string)) error {
		onTarget("Discord.exe")
		onPCM([]byte{1, 2, 3, 4})
		<-ctx.Done()
		stopped <- struct{}{}
		return nil
	}
	a := newApprover("", nil, func(origin string) bool { return origin == "https://good.example" })
	srv := httptest.NewServer(newHelper(t.Context(), a, nil, fake))
	defer srv.Close()

	if _, err := dial(t, srv.URL, "http://insecure.example"); err == nil {
		t.Fatal("insecure origin was upgraded")
	}

	readType := func(c *websocket.Conn) string {
		var m struct{ Type string }
		if err := c.ReadJSON(&m); err != nil {
			t.Fatal(err)
		}
		return m.Type
	}

	bad, err := dial(t, srv.URL, "https://bad.example")
	if err != nil {
		t.Fatal(err)
	}
	if readType(bad) != "pending" || readType(bad) != "denied" {
		t.Fatal("expected a denial")
	}
	if _, _, err := bad.ReadMessage(); err == nil {
		t.Fatal("denied origin kept receiving data")
	}

	good, err := dial(t, srv.URL, "https://good.example")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"pending", "ready", "target"} {
		if got := readType(good); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}
	kind, data, err := good.ReadMessage()
	if err != nil || kind != websocket.BinaryMessage || len(data) != 4 {
		t.Fatalf("unexpected audio: %d %v %v", kind, data, err)
	}

	good.Close()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("capture kept running after the page left")
	}
}
