package signaling

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ICEServer matches the JSON returned by GET /api/config.
type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// ServerConfig holds ICE settings retrieved from the QuickCast server.
type ServerConfig struct {
	ICEServers []ICEServer `json:"iceServers"`
	PublicURL  string      `json:"publicUrl"`
	MaxViewers int         `json:"maxViewers"`
	Version    string      `json:"version"`
}

// Room holds the newly created 9-digit session details.
type Room struct {
	Code          string `json:"code"`
	FormattedCode string `json:"formattedCode"`
	HostToken     string `json:"hostToken"`
	ShortPath     string `json:"shortPath"`
	ShortURL      string `json:"shortUrl"`
}

// Message is a signaling frame exchanged over /ws.
type Message struct {
	Type        string          `json:"type"`
	Role        string          `json:"role,omitempty"`
	Code        string          `json:"code,omitempty"`
	HostToken   string          `json:"hostToken,omitempty"`
	Target      string          `json:"target,omitempty"`
	From        string          `json:"from,omitempty"`
	PeerID      string          `json:"peerId,omitempty"`
	ViewerCount *int            `json:"viewerCount,omitempty"`
	SDP         json.RawMessage `json:"sdp,omitempty"`
	Candidate   json.RawMessage `json:"candidate,omitempty"`
	Message     string          `json:"message,omitempty"`
	ErrorCode   string          `json:"errorCode,omitempty"`
}

// Client handles HTTP room allocation and WebSocket host signaling with the QuickCast server.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a signaling client for baseURL (e.g. "https://cast.example.com").
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// FetchConfig retrieves STUN/TURN configuration from GET /api/config.
func (c *Client) FetchConfig(ctx context.Context) (ServerConfig, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/config", nil)
	if err != nil {
		return ServerConfig{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ServerConfig{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ServerConfig{}, fmt.Errorf("server /api/config returned %d", resp.StatusCode)
	}
	var cfg ServerConfig
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return ServerConfig{}, err
	}
	return cfg, nil
}

// CreateRoom calls POST /api/rooms to allocate a 9-digit short link and host token.
func (c *Client) CreateRoom(ctx context.Context) (Room, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/rooms", nil)
	if err != nil {
		return Room{}, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Room{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		var errBody struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		if errBody.Error != "" {
			return Room{}, errors.New(errBody.Error)
		}
		return Room{}, fmt.Errorf("server /api/rooms returned %d", resp.StatusCode)
	}

	var r Room
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Room{}, err
	}
	if r.ShortURL == "" && r.Code != "" {
		r.ShortURL = c.baseURL + "/" + r.Code
	}
	return r, nil
}

// HostConn is an authenticated host WebSocket connection.
type HostConn struct {
	conn    *websocket.Conn
	writeMu sync.Mutex
	closed  chan struct{}
	once    sync.Once
}

// ConnectHost dials /ws, authenticates as host, and waits for the server "ready" reply.
func (c *Client) ConnectHost(ctx context.Context, room Room) (*HostConn, error) {
	wsURL, origin, err := buildWSURL(c.baseURL)
	if err != nil {
		return nil, err
	}
	headers := http.Header{
		"Origin": []string{origin},
	}
	dialer := websocket.Dialer{
		HandshakeTimeout: 15 * time.Second,
	}
	conn, _, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		return nil, fmt.Errorf("connect signaling websocket: %w", err)
	}

	hc := &HostConn{
		conn:   conn,
		closed: make(chan struct{}),
	}

	if err := hc.Send(Message{
		Type:      "auth",
		Role:      "host",
		Code:      room.Code,
		HostToken: room.HostToken,
	}); err != nil {
		_ = conn.Close()
		return nil, err
	}

	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	var reply Message
	if err := conn.ReadJSON(&reply); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("read host auth reply: %w", err)
	}
	_ = conn.SetReadDeadline(time.Time{})

	if reply.Type == "error" {
		_ = conn.Close()
		return nil, fmt.Errorf("signaling rejected host: %s (%s)", reply.Message, reply.ErrorCode)
	}
	if reply.Type != "ready" {
		_ = conn.Close()
		return nil, fmt.Errorf("unexpected signaling auth response: %s", reply.Type)
	}

	return hc, nil
}

// Send writes a JSON message safely across goroutines.
func (h *HostConn) Send(msg Message) error {
	h.writeMu.Lock()
	defer h.writeMu.Unlock()
	_ = h.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return h.conn.WriteJSON(msg)
}

// Read blocks until the next signaling frame arrives or the connection closes.
func (h *HostConn) Read() (Message, error) {
	var msg Message
	err := h.conn.ReadJSON(&msg)
	return msg, err
}

// End notifies the server that the broadcast ended and closes the socket.
func (h *HostConn) End() {
	h.once.Do(func() {
		_ = h.Send(Message{Type: "end"})
		h.writeMu.Lock()
		_ = h.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
		_ = h.conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
		h.writeMu.Unlock()
		_ = h.conn.Close()
		close(h.closed)
	})
}

func buildWSURL(baseURL string) (wsURL, origin string, err error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", "", err
	}
	origin = u.Scheme + "://" + u.Host
	switch u.Scheme {
	case "https":
		u.Scheme = "wss"
	case "http":
		u.Scheme = "ws"
	default:
		return "", "", fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/ws"
	return u.String(), origin, nil
}
