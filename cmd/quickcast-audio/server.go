package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

const (
	sampleRate = 48000
	channels   = 2
	frameBytes = channels * 2 // signed 16-bit little endian

	maxClients   = 4
	sendQueue    = 50 // about half a second of 10 ms packets
	writeTimeout = 5 * time.Second
)

// captureFunc streams PCM until ctx ends. onTarget reports the executable being
// excluded, or "" while none of them is running.
type captureFunc func(ctx context.Context, exclude []string, onPCM func([]byte), onTarget func(string)) error

type helper struct {
	ctx      context.Context
	approver *approver
	exclude  []string
	capture  captureFunc
	slots    chan struct{}
	upgrader websocket.Upgrader
}

func newHelper(ctx context.Context, a *approver, exclude []string, capture captureFunc) http.Handler {
	h := &helper{
		ctx:      ctx,
		approver: a,
		exclude:  exclude,
		capture:  capture,
		slots:    make(chan struct{}, maxClients),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return validOrigin(r.Header.Get("Origin")) },
		},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /audio", h.handleAudio)
	return mux
}

type message struct {
	kind int
	data []byte
	json any
}

func (h *helper) handleAudio(w http.ResponseWriter, r *http.Request) {
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		http.Error(w, "too many connections", http.StatusServiceUnavailable)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(1024)

	ctx, cancel := context.WithCancel(h.ctx)
	defer cancel()

	// The page never sends anything; reading only detects the disconnect.
	go func() {
		defer cancel()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()

	writeJSON := func(v any) error {
		_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		return conn.WriteJSON(v)
	}

	origin := r.Header.Get("Origin")
	if writeJSON(map[string]any{"type": "pending"}) != nil {
		return
	}
	if !h.approver.approve(origin) {
		log.Printf("acesso negado: %s", origin)
		_ = writeJSON(map[string]any{"type": "denied"})
		return
	}
	if ctx.Err() != nil {
		return
	}
	if writeJSON(map[string]any{
		"type": "ready", "version": version, "sampleRate": sampleRate, "channels": channels,
	}) != nil {
		return
	}
	log.Printf("enviando áudio para %s", origin)
	defer log.Printf("áudio encerrado para %s", origin)

	queue := make(chan message, sendQueue)
	captureErr := make(chan error, 1)
	go func() {
		captureErr <- h.capture(ctx, h.exclude,
			func(pcm []byte) {
				// Never block the capture: late audio is worse than a gap.
				select {
				case queue <- message{kind: websocket.BinaryMessage, data: pcm}:
				default:
				}
			},
			func(name string) {
				if name == "" {
					log.Print("Discord não está aberto; capturando tudo")
				} else {
					log.Printf("capturando tudo, menos %s", name)
				}
				select {
				case queue <- message{json: map[string]any{"type": "target", "excluding": name}}:
				case <-ctx.Done():
				}
			})
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case err := <-captureErr:
			if err != nil && ctx.Err() == nil {
				log.Printf("falha na captura: %v", err)
				_ = writeJSON(map[string]any{"type": "error", "message": err.Error()})
			}
			return
		case m := <-queue:
			if m.json != nil {
				err = writeJSON(m.json)
			} else {
				_ = conn.SetWriteDeadline(time.Now().Add(writeTimeout))
				err = conn.WriteMessage(m.kind, m.data)
			}
			if err != nil {
				return
			}
		}
	}
}
