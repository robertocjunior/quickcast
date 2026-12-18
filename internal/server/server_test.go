package server_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/robertocjunior/quickcast/internal/config"
	"github.com/robertocjunior/quickcast/internal/server"
	"github.com/robertocjunior/quickcast/web"
)

func newTestServer(t *testing.T) (*httptest.Server, *server.Server) {
	t.Helper()
	staticFS, err := web.StaticFS()
	if err != nil {
		t.Fatalf("web.StaticFS error: %v", err)
	}
	cfg := config.Config{
		Addr:             ":0",
		PublicURL:        "https://cast.example.com",
		Domain:           "cast.example.com",
		ICEServers:       []config.ICEServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
		MaxRooms:         10,
		MaxViewers:       4,
		MaxMessageBytes:  64 * 1024,
		HostConnectTTL:   30 * time.Second,
		CreateRatePerMin: 20,
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv, err := server.New(cfg, staticFS, logger, "test")
	if err != nil {
		t.Fatalf("server.New error: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, srv
}

func TestHTTPHealthConfigAndShortLinkRouting(t *testing.T) {
	ts, _ := newTestServer(t)

	// Healthcheck and security headers.
	resp, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz error: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want 200", resp.StatusCode)
	}
	if resp.Header.Get("X-Frame-Options") != "DENY" || resp.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("missing expected security headers: %v", resp.Header)
	}

	// Create room returns 9-digit code and short link.
	createResp, err := http.Post(ts.URL+"/api/rooms", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/rooms error: %v", err)
	}
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/rooms status = %d, want 201", createResp.StatusCode)
	}
	var created struct {
		Code      string `json:"code"`
		HostToken string `json:"hostToken"`
		ShortPath string `json:"shortPath"`
		ShortURL  string `json:"shortUrl"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if len(created.Code) != 9 || created.HostToken == "" {
		t.Fatalf("unexpected created room: %+v", created)
	}
	if created.ShortURL != "https://cast.example.com/"+created.Code {
		t.Fatalf("ShortURL = %q, want https://cast.example.com/%s", created.ShortURL, created.Code)
	}

	// Direct 9-digit short path serves HTML app.
	pageResp, err := http.Get(ts.URL + "/" + created.Code)
	if err != nil {
		t.Fatalf("GET short link error: %v", err)
	}
	defer pageResp.Body.Close()
	if pageResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /%s status = %d, want 200", created.Code, pageResp.StatusCode)
	}

	// Formatted short path redirects to canonical 9-digit path.
	dashed := created.Code[0:3] + "-" + created.Code[3:6] + "-" + created.Code[6:9]
	noRedirectClient := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	redirResp, err := noRedirectClient.Get(ts.URL + "/" + dashed)
	if err != nil {
		t.Fatalf("GET dashed short link error: %v", err)
	}
	defer redirResp.Body.Close()
	if redirResp.StatusCode != http.StatusFound || redirResp.Header.Get("Location") != "/"+created.Code {
		t.Fatalf("expected 302 -> /%s, got %d -> %q", created.Code, redirResp.StatusCode, redirResp.Header.Get("Location"))
	}

	// Unknown path returns 404.
	notFoundResp, err := http.Get(ts.URL + "/not-a-code")
	if err != nil {
		t.Fatalf("GET /not-a-code error: %v", err)
	}
	defer notFoundResp.Body.Close()
	if notFoundResp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /not-a-code status = %d, want 404", notFoundResp.StatusCode)
	}
}

func TestWebSocketOriginRejection(t *testing.T) {
	ts, _ := newTestServer(t)
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"

	headers := http.Header{"Origin": []string{"https://evil.invalid"}}
	_, resp, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if err == nil {
		t.Fatal("expected websocket dial with disallowed origin to fail")
	}
	if resp == nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for cross-origin websocket, got resp=%v err=%v", resp, err)
	}
}

func TestWebRTCSignalingEndToEnd(t *testing.T) {
	ts, _ := newTestServer(t)
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"

	// Create room.
	resp, err := http.Post(ts.URL+"/api/rooms", "application/json", nil)
	if err != nil {
		t.Fatalf("POST /api/rooms error: %v", err)
	}
	var created struct {
		Code      string `json:"code"`
		HostToken string `json:"hostToken"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create room: %v", err)
	}
	resp.Body.Close()

	// Connect host.
	hostWS, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("host ws dial error: %v", err)
	}
	defer hostWS.Close()

	if err := hostWS.WriteJSON(map[string]any{
		"type":      "auth",
		"role":      "host",
		"code":      created.Code,
		"hostToken": created.HostToken,
	}); err != nil {
		t.Fatalf("host auth write error: %v", err)
	}

	var hostReady map[string]any
	if err := hostWS.ReadJSON(&hostReady); err != nil {
		t.Fatalf("host ready read error: %v", err)
	}
	if hostReady["type"] != "ready" || hostReady["role"] != "host" {
		t.Fatalf("unexpected host ready message: %+v", hostReady)
	}

	// Connect viewer.
	viewerWS, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("viewer ws dial error: %v", err)
	}
	defer viewerWS.Close()

	if err := viewerWS.WriteJSON(map[string]any{
		"type": "auth",
		"role": "viewer",
		"code": created.Code,
	}); err != nil {
		t.Fatalf("viewer auth write error: %v", err)
	}

	var viewerReady map[string]any
	if err := viewerWS.ReadJSON(&viewerReady); err != nil {
		t.Fatalf("viewer ready read error: %v", err)
	}
	peerID, _ := viewerReady["peerId"].(string)
	if viewerReady["type"] != "ready" || peerID == "" {
		t.Fatalf("unexpected viewer ready message: %+v", viewerReady)
	}

	// Host receives viewer_joined.
	var joined map[string]any
	if err := hostWS.ReadJSON(&joined); err != nil {
		t.Fatalf("host viewer_joined read error: %v", err)
	}
	if joined["type"] != "viewer_joined" || joined["peerId"] != peerID {
		t.Fatalf("unexpected viewer_joined: %+v", joined)
	}

	// Host sends SDP offer -> viewer receives it.
	if err := hostWS.WriteJSON(map[string]any{
		"type":   "offer",
		"target": peerID,
		"sdp":    map[string]string{"type": "offer", "sdp": "v=0-test-offer"},
	}); err != nil {
		t.Fatalf("host offer write error: %v", err)
	}
	var gotOffer map[string]any
	if err := viewerWS.ReadJSON(&gotOffer); err != nil {
		t.Fatalf("viewer offer read error: %v", err)
	}
	if gotOffer["type"] != "offer" || gotOffer["from"] != "host" {
		t.Fatalf("unexpected offer message: %+v", gotOffer)
	}

	// Host pauses the video -> viewer receives the paused state.
	if err := hostWS.WriteJSON(map[string]any{
		"type":   "state",
		"target": peerID,
		"paused": true,
	}); err != nil {
		t.Fatalf("host state write error: %v", err)
	}
	var gotState map[string]any
	if err := viewerWS.ReadJSON(&gotState); err != nil {
		t.Fatalf("viewer state read error: %v", err)
	}
	if gotState["type"] != "state" || gotState["from"] != "host" || gotState["paused"] != true {
		t.Fatalf("unexpected state message: %+v", gotState)
	}

	// A viewer cannot send state to anyone.
	if err := viewerWS.WriteJSON(map[string]any{"type": "state", "target": peerID, "paused": false}); err != nil {
		t.Fatalf("viewer state write error: %v", err)
	}

	// Viewer sends SDP answer -> host receives it.
	if err := viewerWS.WriteJSON(map[string]any{
		"type": "answer",
		"sdp":  map[string]string{"type": "answer", "sdp": "v=0-test-answer"},
	}); err != nil {
		t.Fatalf("viewer answer write error: %v", err)
	}
	var gotAnswer map[string]any
	if err := hostWS.ReadJSON(&gotAnswer); err != nil {
		t.Fatalf("host answer read error: %v", err)
	}
	if gotAnswer["type"] != "answer" || gotAnswer["from"] != peerID {
		t.Fatalf("unexpected answer message: %+v", gotAnswer)
	}

	// Host ends broadcast -> viewer receives stream_ended.
	if err := hostWS.WriteJSON(map[string]any{"type": "end"}); err != nil {
		t.Fatalf("host end write error: %v", err)
	}
	var ended map[string]any
	if err := viewerWS.ReadJSON(&ended); err != nil {
		t.Fatalf("viewer stream_ended read error: %v", err)
	}
	if ended["type"] != "stream_ended" {
		t.Fatalf("expected stream_ended, got %+v", ended)
	}
}
