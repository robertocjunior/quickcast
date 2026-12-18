package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/robertocjunior/quickcast/internal/room"
)

const (
	wsAuthTimeout  = 10 * time.Second
	wsWriteWait    = 10 * time.Second
	wsPongWait     = 60 * time.Second
	wsPingInterval = 25 * time.Second
)

type signalMessage struct {
	Type        string          `json:"type"`
	Role        string          `json:"role,omitempty"`
	Code        string          `json:"code,omitempty"`
	HostToken   string          `json:"hostToken,omitempty"`
	Target      string          `json:"target,omitempty"`
	From        string          `json:"from,omitempty"`
	PeerID      string          `json:"peerId,omitempty"`
	ViewerCount *int            `json:"viewerCount,omitempty"`
	Paused      *bool           `json:"paused,omitempty"`
	SDP         json.RawMessage `json:"sdp,omitempty"`
	Candidate   json.RawMessage `json:"candidate,omitempty"`
	Message     string          `json:"message,omitempty"`
	ErrorCode   string          `json:"errorCode,omitempty"`
}

func (s *Server) checkWSOrigin(r *http.Request) bool {
	origin := strings.TrimRight(strings.TrimSpace(r.Header.Get("Origin")), "/")
	if origin == "" {
		// Non-browser clients (e.g. health/tests) may omit Origin; browsers always send it.
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}

	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	if fwdHost := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); fwdHost != "" {
		first := strings.TrimSpace(strings.Split(fwdHost, ",")[0])
		if strings.EqualFold(u.Host, first) {
			return true
		}
	}
	if s.cfg.PublicURL != "" && strings.EqualFold(origin, s.cfg.PublicURL) {
		return true
	}
	if s.cfg.Domain != "" && strings.EqualFold(u.Host, s.cfg.Domain) {
		return true
	}
	for _, allowed := range s.cfg.AllowedOrigins {
		if strings.EqualFold(origin, allowed) {
			return true
		}
	}
	return false
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin:     s.checkWSOrigin,
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Debug("websocket upgrade failed", "err", err)
		return
	}
	defer conn.Close()

	conn.SetReadLimit(s.cfg.MaxMessageBytes)
	_ = conn.SetReadDeadline(time.Now().Add(wsAuthTimeout))

	_, rawAuth, err := conn.ReadMessage()
	if err != nil {
		return
	}

	var auth signalMessage
	if err := json.Unmarshal(rawAuth, &auth); err != nil || auth.Type != "auth" {
		writeWSError(conn, "invalid_auth", "Expected initial auth message")
		return
	}

	code, ok := room.NormalizeCode(auth.Code)
	if !ok {
		writeWSError(conn, "invalid_code", "Room code must be 9 digits")
		return
	}

	isHost := auth.Role == "host"
	if !isHost && auth.Role != "viewer" {
		writeWSError(conn, "invalid_role", "Role must be host or viewer")
		return
	}

	peerID, err := room.GenerateToken(12)
	if err != nil {
		writeWSError(conn, "internal_error", "Failed to initialize peer")
		return
	}
	if isHost {
		peerID = "host"
	}

	peer := room.NewPeer(peerID, isHost)
	defer peer.Close()

	if isHost {
		if err := s.rooms.AttachHost(code, auth.HostToken, peer); err != nil {
			writeWSError(conn, mapRoomErrorCode(err), err.Error())
			return
		}
		zero := 0
		if !peer.Send(mustMarshal(signalMessage{
			Type:        "ready",
			Role:        "host",
			Code:        code,
			ViewerCount: &zero,
		})) {
			return
		}
		s.logger.Info("host connected", "code", code)
	} else {
		host, viewerCount, err := s.rooms.AttachViewer(code, peer)
		if err != nil {
			writeWSError(conn, mapRoomErrorCode(err), err.Error())
			return
		}
		if !peer.Send(mustMarshal(signalMessage{
			Type:   "ready",
			Role:   "viewer",
			Code:   code,
			PeerID: peer.ID,
		})) {
			s.rooms.Detach(code, peer.ID, false)
			return
		}
		vc := viewerCount
		host.Send(mustMarshal(signalMessage{
			Type:        "viewer_joined",
			PeerID:      peer.ID,
			ViewerCount: &vc,
		}))
		s.logger.Info("viewer connected", "code", code, "peer", peer.ID, "viewers", viewerCount)
	}

	defer func() {
		res := s.rooms.Detach(code, peer.ID, isHost)
		if res.HostEnded {
			endedPayload := mustMarshal(signalMessage{Type: "stream_ended"})
			for _, v := range res.Viewers {
				v.Send(endedPayload)
				v.Close()
			}
			s.logger.Info("host disconnected; room closed", "code", code, "notifiedViewers", len(res.Viewers))
		} else if res.Host != nil {
			vc := res.ViewerCount
			res.Host.Send(mustMarshal(signalMessage{
				Type:        "viewer_left",
				PeerID:      peer.ID,
				ViewerCount: &vc,
			}))
			s.logger.Info("viewer disconnected", "code", code, "peer", peer.ID, "viewers", res.ViewerCount)
		}
	}()

	_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		s.wsWritePump(conn, peer)
	}()

	for {
		msgType, raw, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if msgType != websocket.TextMessage {
			continue
		}

		var msg signalMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "offer", "ice":
			if isHost {
				if msg.Target == "" {
					continue
				}
				target := s.rooms.GetViewer(code, msg.Target)
				if target == nil {
					continue
				}
				target.Send(mustMarshal(signalMessage{
					Type:      msg.Type,
					From:      "host",
					SDP:       msg.SDP,
					Candidate: msg.Candidate,
				}))
			} else if msg.Type == "ice" {
				host := s.rooms.GetHost(code)
				if host == nil {
					continue
				}
				host.Send(mustMarshal(signalMessage{
					Type:      "ice",
					From:      peer.ID,
					Candidate: msg.Candidate,
				}))
			}
		case "state":
			// Host tells one viewer whether the video is paused.
			if !isHost || msg.Target == "" || msg.Paused == nil {
				continue
			}
			target := s.rooms.GetViewer(code, msg.Target)
			if target == nil {
				continue
			}
			target.Send(mustMarshal(signalMessage{
				Type:   "state",
				From:   "host",
				Paused: msg.Paused,
			}))
		case "answer":
			if !isHost {
				host := s.rooms.GetHost(code)
				if host == nil {
					continue
				}
				host.Send(mustMarshal(signalMessage{
					Type: "answer",
					From: peer.ID,
					SDP:  msg.SDP,
				}))
			}
		case "end":
			if isHost {
				peer.Close()
				<-writerDone
				return
			}
		}
	}

	peer.Close()
	<-writerDone
}

func (s *Server) wsWritePump(conn *websocket.Conn, peer *room.Peer) {
	ticker := time.NewTicker(wsPingInterval)
	defer ticker.Stop()

	for {
		select {
		case payload := <-peer.Outbox():
			_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-peer.Done():
			// Drain any final queued notification (such as stream_ended) before closing.
			for {
				select {
				case payload := <-peer.Outbox():
					_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
					_ = conn.WriteMessage(websocket.TextMessage, payload)
				default:
					_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
					_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
					return
				}
			}
		case <-ticker.C:
			_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func writeWSError(conn *websocket.Conn, errCode, message string) {
	_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
	_ = conn.WriteMessage(websocket.TextMessage, mustMarshal(signalMessage{
		Type:      "error",
		ErrorCode: errCode,
		Message:   message,
	}))
	_ = conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, errCode))
}

func mapRoomErrorCode(err error) string {
	switch {
	case errors.Is(err, room.ErrRoomNotFound):
		return "room_not_found"
	case errors.Is(err, room.ErrRoomFull):
		return "room_full"
	case errors.Is(err, room.ErrInvalidHostToken):
		return "invalid_host_token"
	case errors.Is(err, room.ErrHostAlreadyLive):
		return "host_already_live"
	case errors.Is(err, room.ErrHostNotReady):
		return "host_not_ready"
	default:
		return "internal_error"
	}
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		return []byte(`{"type":"error","errorCode":"marshal_error"}`)
	}
	return b
}
