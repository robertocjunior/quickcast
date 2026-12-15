package room

import (
	"crypto/subtle"
	"errors"
	"sync"
	"time"
)

var (
	ErrRoomNotFound     = errors.New("room not found")
	ErrRoomLimitReached = errors.New("maximum concurrent rooms reached")
	ErrRoomFull         = errors.New("room viewer limit reached")
	ErrInvalidHostToken = errors.New("invalid host token")
	ErrHostAlreadyLive  = errors.New("room already has an active host")
	ErrHostNotReady     = errors.New("host has not started streaming yet")
)

const sendQueueSize = 64

// Peer represents a connected WebSocket participant (host or viewer).
type Peer struct {
	ID        string
	IsHost    bool
	send      chan []byte
	closeOnce sync.Once
	closed    chan struct{}
}

// NewPeer allocates a peer with a bounded outbound queue.
func NewPeer(id string, isHost bool) *Peer {
	return &Peer{
		ID:     id,
		IsHost: isHost,
		send:   make(chan []byte, sendQueueSize),
		closed: make(chan struct{}),
	}
}

// Send enqueues a message without blocking. Returns false if the peer is
// closed or its buffer is full.
func (p *Peer) Send(msg []byte) bool {
	select {
	case <-p.closed:
		return false
	default:
	}
	select {
	case p.send <- msg:
		return true
	case <-p.closed:
		return false
	default:
		return false
	}
}

// Outbox returns the channel of outbound frames for the writer goroutine.
func (p *Peer) Outbox() <-chan []byte {
	return p.send
}

// Done is closed when the peer is shut down.
func (p *Peer) Done() <-chan struct{} {
	return p.closed
}

// Close marks the peer as closed cleanly.
func (p *Peer) Close() {
	p.closeOnce.Do(func() {
		close(p.closed)
	})
}

// RoomInfo holds public, non-sensitive room state.
type RoomInfo struct {
	Code        string    `json:"code"`
	Formatted   string    `json:"formattedCode"`
	Live        bool      `json:"live"`
	ViewerCount int       `json:"viewerCount"`
	MaxViewers  int       `json:"maxViewers"`
	CreatedAt   time.Time `json:"createdAt"`
}

type session struct {
	code      string
	hostToken string
	createdAt time.Time
	host      *Peer
	viewers   map[string]*Peer
}

// Manager coordinates active screen-sharing rooms safely across goroutines.
type Manager struct {
	mu             sync.RWMutex
	rooms          map[string]*session
	maxRooms       int
	maxViewers     int
	hostConnectTTL time.Duration
	now            func() time.Time
}

// NewManager creates a new room manager with capacity limits.
func NewManager(maxRooms, maxViewers int, hostConnectTTL time.Duration) *Manager {
	if maxRooms <= 0 {
		maxRooms = 100
	}
	if maxViewers <= 0 {
		maxViewers = 16
	}
	if hostConnectTTL <= 0 {
		hostConnectTTL = 45 * time.Second
	}
	return &Manager{
		rooms:          make(map[string]*session),
		maxRooms:       maxRooms,
		maxViewers:     maxViewers,
		hostConnectTTL: hostConnectTTL,
		now:            time.Now,
	}
}

// CreateRoom allocates a unique 9-digit room code and host secret token.
func (m *Manager) CreateRoom() (code, hostToken string, createdAt time.Time, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.cleanupStaleLocked(m.now())

	if len(m.rooms) >= m.maxRooms {
		return "", "", time.Time{}, ErrRoomLimitReached
	}

	for range 32 {
		candidate, genErr := GenerateCode()
		if genErr != nil {
			return "", "", time.Time{}, genErr
		}
		if _, exists := m.rooms[candidate]; !exists {
			code = candidate
			break
		}
	}
	if code == "" {
		return "", "", time.Time{}, errors.New("could not allocate unique room code")
	}

	hostToken, err = GenerateToken(32)
	if err != nil {
		return "", "", time.Time{}, err
	}

	now := m.now().UTC()
	m.rooms[code] = &session{
		code:      code,
		hostToken: hostToken,
		createdAt: now,
		viewers:   make(map[string]*Peer),
	}
	return code, hostToken, now, nil
}

// Info returns public room details if the room exists.
func (m *Manager) Info(code string) (RoomInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.rooms[code]
	if !ok {
		return RoomInfo{}, false
	}
	return RoomInfo{
		Code:        s.code,
		Formatted:   FormatCode(s.code),
		Live:        s.host != nil,
		ViewerCount: len(s.viewers),
		MaxViewers:  m.maxViewers,
		CreatedAt:   s.createdAt,
	}, true
}

// AttachHost authenticates and attaches the host peer to a room.
func (m *Manager) AttachHost(code, hostToken string, peer *Peer) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.rooms[code]
	if !ok {
		return ErrRoomNotFound
	}
	if subtle.ConstantTimeCompare([]byte(s.hostToken), []byte(hostToken)) != 1 {
		return ErrInvalidHostToken
	}
	if s.host != nil {
		return ErrHostAlreadyLive
	}
	s.host = peer
	return nil
}

// AttachViewer adds a viewer to a live room and returns the host peer plus the
// updated viewer count.
func (m *Manager) AttachViewer(code string, peer *Peer) (*Peer, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.rooms[code]
	if !ok {
		return nil, 0, ErrRoomNotFound
	}
	if s.host == nil {
		return nil, 0, ErrHostNotReady
	}
	if len(s.viewers) >= m.maxViewers {
		return nil, 0, ErrRoomFull
	}
	s.viewers[peer.ID] = peer
	return s.host, len(s.viewers), nil
}

// DetachResult describes the cleanup consequences of a peer leaving.
type DetachResult struct {
	HostEnded   bool
	Host        *Peer
	Viewers     []*Peer
	ViewerCount int
}

// Detach removes a peer from its room. If the host leaves, the room is deleted
// and all connected viewers are returned so the caller can notify and close them.
func (m *Manager) Detach(code, peerID string, isHost bool) DetachResult {
	m.mu.Lock()
	defer m.mu.Unlock()

	s, ok := m.rooms[code]
	if !ok {
		return DetachResult{}
	}

	if isHost {
		if s.host == nil || s.host.ID != peerID {
			return DetachResult{}
		}
		viewers := make([]*Peer, 0, len(s.viewers))
		for _, v := range s.viewers {
			viewers = append(viewers, v)
		}
		delete(m.rooms, code)
		return DetachResult{
			HostEnded: true,
			Viewers:   viewers,
		}
	}

	if _, exists := s.viewers[peerID]; !exists {
		return DetachResult{}
	}
	delete(s.viewers, peerID)
	return DetachResult{
		Host:        s.host,
		ViewerCount: len(s.viewers),
	}
}

// GetHost returns the active host peer for a room, if present.
func (m *Manager) GetHost(code string) *Peer {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.rooms[code]
	if !ok {
		return nil
	}
	return s.host
}

// GetViewer returns a specific viewer peer in a room, if present.
func (m *Manager) GetViewer(code, viewerID string) *Peer {
	m.mu.RLock()
	defer m.mu.RUnlock()

	s, ok := m.rooms[code]
	if !ok {
		return nil
	}
	return s.viewers[viewerID]
}

// ActiveCount returns the number of currently active rooms.
func (m *Manager) ActiveCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.rooms)
}

// CleanupStale removes rooms whose host never connected before HostConnectTTL.
func (m *Manager) CleanupStale() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cleanupStaleLocked(m.now())
}

func (m *Manager) cleanupStaleLocked(now time.Time) int {
	removed := 0
	for code, s := range m.rooms {
		if s.host == nil && now.Sub(s.createdAt) > m.hostConnectTTL {
			delete(m.rooms, code)
			removed++
		}
	}
	return removed
}
