package signaling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
)

func TestClientConfigRoomAndHostWS(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ServerConfig{
			ICEServers: []ICEServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
			PublicURL:  "https://cast.example.com",
			MaxViewers: 16,
		})
	})
	mux.HandleFunc("POST /api/rooms", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(Room{
			Code:          "482910374",
			FormattedCode: "482 910 374",
			HostToken:     "secret-host-token",
			ShortPath:     "/482910374",
			ShortURL:      "https://cast.example.com/482910374",
		})
	})
	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		var auth Message
		if err := conn.ReadJSON(&auth); err != nil {
			return
		}
		if auth.Type != "auth" || auth.Role != "host" || auth.HostToken != "secret-host-token" {
			_ = conn.WriteJSON(Message{Type: "error", ErrorCode: "invalid_auth"})
			return
		}
		zero := 0
		_ = conn.WriteJSON(Message{Type: "ready", Role: "host", Code: auth.Code, ViewerCount: &zero})
		var endMsg Message
		_ = conn.ReadJSON(&endMsg)
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := NewClient(ts.URL)
	ctx := context.Background()

	cfg, err := client.FetchConfig(ctx)
	if err != nil {
		t.Fatalf("FetchConfig error: %v", err)
	}
	if len(cfg.ICEServers) != 1 || cfg.MaxViewers != 16 {
		t.Fatalf("unexpected ServerConfig: %+v", cfg)
	}

	room, err := client.CreateRoom(ctx)
	if err != nil {
		t.Fatalf("CreateRoom error: %v", err)
	}
	if room.Code != "482910374" || room.HostToken != "secret-host-token" {
		t.Fatalf("unexpected Room: %+v", room)
	}

	hc, err := client.ConnectHost(ctx, room)
	if err != nil {
		t.Fatalf("ConnectHost error: %v", err)
	}
	hc.End()
}
