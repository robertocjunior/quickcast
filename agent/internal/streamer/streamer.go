package streamer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/pion/rtcp"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"github.com/robertocjunior/quickcast/agent/internal/signaling"
)

// Callbacks notifies the tray/UI about live session state changes.
type Callbacks struct {
	OnViewerCount   func(count int)
	OnRequestKey    func()
	OnSessionClosed func(err error)
}

// Broadcaster fans out a single H.264 video track and Opus audio track to N WebRTC viewers.
type Broadcaster struct {
	api        *webrtc.API
	iceServers []webrtc.ICEServer
	videoTrack *webrtc.TrackLocalStaticSample
	audioTrack *webrtc.TrackLocalStaticSample
	hostConn   *signaling.HostConn
	callbacks  Callbacks
	logger     *slog.Logger

	mu      sync.Mutex
	peers   map[string]*peerState
	closed  bool
	closeCh chan struct{}
}

type peerState struct {
	pc            *webrtc.PeerConnection
	remoteDescSet bool
	pendingICE    []webrtc.ICECandidateInit
}

// New creates a Pion WebRTC multi-viewer broadcaster wired to an authenticated host signaling socket.
func New(serverCfg signaling.ServerConfig, hostConn *signaling.HostConn, cb Callbacks, logger *slog.Logger) (*Broadcaster, error) {
	if logger == nil {
		logger = slog.Default()
	}

	m := &webrtc.MediaEngine{}
	// Register Constrained Baseline H.264 (42e01f) with packetization-mode=1 for universal browser playback.
	if err := m.RegisterCodec(webrtc.RTPCodecParameters{
		RTPCodecCapability: webrtc.RTPCodecCapability{
			MimeType:    webrtc.MimeTypeH264,
			ClockRate:   90000,
			SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f",
			RTCPFeedback: []webrtc.RTCPFeedback{
				{Type: "nack"},
				{Type: "nack", Parameter: "pli"},
				{Type: "ccm", Parameter: "fir"},
			},
		},
		PayloadType: 102,
	}, webrtc.RTPCodecTypeVideo); err != nil {
		return nil, fmt.Errorf("register h264 codec: %w", err)
	}

	if err := m.RegisterCodec(webrtc.RTPCodecParameters{
		RTPCodecCapability: webrtc.RTPCodecCapability{
			MimeType:    webrtc.MimeTypeOpus,
			ClockRate:   48000,
			Channels:    2,
			SDPFmtpLine: "minptime=10;useinbandfec=1;stereo=1;sprop-stereo=1",
		},
		PayloadType: 111,
	}, webrtc.RTPCodecTypeAudio); err != nil {
		return nil, fmt.Errorf("register opus codec: %w", err)
	}

	api := webrtc.NewAPI(webrtc.WithMediaEngine(m))

	videoTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{
			MimeType:    webrtc.MimeTypeH264,
			ClockRate:   90000,
			SDPFmtpLine: "level-asymmetry-allowed=1;packetization-mode=1;profile-level-id=42e01f",
		},
		"quickcast-video",
		"quickcast-screen",
	)
	if err != nil {
		return nil, fmt.Errorf("create video track: %w", err)
	}

	audioTrack, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{
			MimeType:    webrtc.MimeTypeOpus,
			ClockRate:   48000,
			Channels:    2,
			SDPFmtpLine: "minptime=10;useinbandfec=1;stereo=1;sprop-stereo=1",
		},
		"quickcast-audio",
		"quickcast-screen",
	)
	if err != nil {
		return nil, fmt.Errorf("create audio track: %w", err)
	}

	iceServers := make([]webrtc.ICEServer, 0, len(serverCfg.ICEServers))
	for _, s := range serverCfg.ICEServers {
		if len(s.URLs) == 0 {
			continue
		}
		iceServers = append(iceServers, webrtc.ICEServer{
			URLs:           s.URLs,
			Username:       s.Username,
			Credential:     s.Credential,
			CredentialType: webrtc.ICECredentialTypePassword,
		})
	}
	if len(iceServers) == 0 {
		iceServers = []webrtc.ICEServer{
			{URLs: []string{"stun:stun.l.google.com:19302", "stun:stun1.l.google.com:19302"}},
		}
	}

	return &Broadcaster{
		api:        api,
		iceServers: iceServers,
		videoTrack: videoTrack,
		audioTrack: audioTrack,
		hostConn:   hostConn,
		callbacks:  cb,
		logger:     logger,
		peers:      make(map[string]*peerState),
		closeCh:    make(chan struct{}),
	}, nil
}

// WriteVideoFrame pushes an encoded Annex-B H.264 access unit to all viewers.
func (b *Broadcaster) WriteVideoFrame(data []byte, duration time.Duration) error {
	if len(data) == 0 {
		return nil
	}
	return b.videoTrack.WriteSample(media.Sample{
		Data:     data,
		Duration: duration,
	})
}

// WriteAudioFrame pushes an encoded Opus packet (typically 20ms) to all viewers.
func (b *Broadcaster) WriteAudioFrame(data []byte, duration time.Duration) error {
	if len(data) == 0 {
		return nil
	}
	return b.audioTrack.WriteSample(media.Sample{
		Data:     data,
		Duration: duration,
	})
}

// Run processes signaling events until ctx is cancelled or the server closes the connection.
func (b *Broadcaster) Run(ctx context.Context) {
	go func() {
		select {
		case <-ctx.Done():
			b.Close()
		case <-b.closeCh:
		}
	}()

	var exitErr error
	for {
		msg, err := b.hostConn.Read()
		if err != nil {
			if ctx.Err() == nil && !b.isClosed() {
				exitErr = err
			}
			break
		}

		switch msg.Type {
		case "viewer_joined":
			if msg.ViewerCount != nil && b.callbacks.OnViewerCount != nil {
				b.callbacks.OnViewerCount(*msg.ViewerCount)
			}
			if err := b.addViewer(msg.PeerID); err != nil {
				b.logger.Warn("failed to add viewer", "peerId", msg.PeerID, "err", err)
			}
		case "viewer_left":
			b.removeViewer(msg.PeerID)
			if msg.ViewerCount != nil && b.callbacks.OnViewerCount != nil {
				b.callbacks.OnViewerCount(*msg.ViewerCount)
			}
		case "answer":
			if err := b.handleAnswer(msg.From, msg.SDP); err != nil {
				b.logger.Warn("failed to handle viewer answer", "peerId", msg.From, "err", err)
				b.removeViewer(msg.From)
			}
		case "ice":
			b.handleICE(msg.From, msg.Candidate)
		case "error":
			exitErr = fmt.Errorf("signaling error: %s", msg.Message)
			b.Close()
			goto done
		}
	}

done:
	b.Close()
	if b.callbacks.OnSessionClosed != nil {
		b.callbacks.OnSessionClosed(exitErr)
	}
}

func (b *Broadcaster) addViewer(peerID string) error {
	if peerID == "" {
		return nil
	}
	b.removeViewer(peerID)

	pc, err := b.api.NewPeerConnection(webrtc.Configuration{
		ICEServers: b.iceServers,
	})
	if err != nil {
		return err
	}

	videoSender, err := pc.AddTrack(b.videoTrack)
	if err != nil {
		_ = pc.Close()
		return err
	}
	audioSender, err := pc.AddTrack(b.audioTrack)
	if err != nil {
		_ = pc.Close()
		return err
	}

	// Read RTCP feedback on video sender to emit immediate keyframes on PLI/FIR.
	go b.readRTCP(videoSender, true)
	go b.readRTCP(audioSender, false)

	pc.OnICECandidate(func(c *webrtc.ICECandidate) {
		if c == nil {
			return
		}
		raw, err := json.Marshal(c.ToJSON())
		if err != nil {
			return
		}
		_ = b.hostConn.Send(signaling.Message{
			Type:      "ice",
			Target:    peerID,
			Candidate: raw,
		})
	})

	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		switch state {
		case webrtc.PeerConnectionStateConnected:
			if b.callbacks.OnRequestKey != nil {
				b.callbacks.OnRequestKey()
			}
		case webrtc.PeerConnectionStateFailed, webrtc.PeerConnectionStateClosed:
			b.removeViewer(peerID)
		}
	})

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		_ = pc.Close()
		return nil
	}
	b.peers[peerID] = &peerState{pc: pc}
	b.mu.Unlock()

	offer, err := pc.CreateOffer(nil)
	if err != nil {
		b.removeViewer(peerID)
		return err
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		b.removeViewer(peerID)
		return err
	}

	rawSDP, err := json.Marshal(pc.LocalDescription())
	if err != nil {
		b.removeViewer(peerID)
		return err
	}
	if err := b.hostConn.Send(signaling.Message{
		Type:   "offer",
		Target: peerID,
		SDP:    rawSDP,
	}); err != nil {
		b.removeViewer(peerID)
		return err
	}

	return nil
}

func (b *Broadcaster) readRTCP(sender *webrtc.RTPSender, watchKeyframe bool) {
	for {
		pkts, _, err := sender.ReadRTCP()
		if err != nil {
			return
		}
		if !watchKeyframe || b.callbacks.OnRequestKey == nil {
			continue
		}
		for _, pkt := range pkts {
			switch pkt.(type) {
			case *rtcp.PictureLossIndication, *rtcp.FullIntraRequest:
				b.callbacks.OnRequestKey()
			}
		}
	}
}

func (b *Broadcaster) handleAnswer(peerID string, rawSDP json.RawMessage) error {
	if peerID == "" || len(rawSDP) == 0 {
		return nil
	}
	var desc webrtc.SessionDescription
	if err := json.Unmarshal(rawSDP, &desc); err != nil {
		return err
	}

	b.mu.Lock()
	ps := b.peers[peerID]
	b.mu.Unlock()
	if ps == nil {
		return nil
	}

	if err := ps.pc.SetRemoteDescription(desc); err != nil {
		return err
	}

	b.mu.Lock()
	ps.remoteDescSet = true
	pending := ps.pendingICE
	ps.pendingICE = nil
	b.mu.Unlock()

	for _, cand := range pending {
		_ = ps.pc.AddICECandidate(cand)
	}
	if b.callbacks.OnRequestKey != nil {
		b.callbacks.OnRequestKey()
	}
	return nil
}

func (b *Broadcaster) handleICE(peerID string, rawCand json.RawMessage) {
	if peerID == "" || len(rawCand) == 0 {
		return
	}
	var cand webrtc.ICECandidateInit
	if err := json.Unmarshal(rawCand, &cand); err != nil {
		return
	}

	b.mu.Lock()
	ps := b.peers[peerID]
	if ps == nil {
		b.mu.Unlock()
		return
	}
	if !ps.remoteDescSet {
		ps.pendingICE = append(ps.pendingICE, cand)
		b.mu.Unlock()
		return
	}
	b.mu.Unlock()

	_ = ps.pc.AddICECandidate(cand)
}

func (b *Broadcaster) removeViewer(peerID string) {
	b.mu.Lock()
	ps := b.peers[peerID]
	delete(b.peers, peerID)
	b.mu.Unlock()
	if ps != nil {
		_ = ps.pc.Close()
	}
}

func (b *Broadcaster) isClosed() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

// Close shuts down all viewer peer connections and ends the host signaling socket.
func (b *Broadcaster) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	peers := make([]*peerState, 0, len(b.peers))
	for k, ps := range b.peers {
		peers = append(peers, ps)
		delete(b.peers, k)
	}
	close(b.closeCh)
	b.mu.Unlock()

	for _, ps := range peers {
		_ = ps.pc.Close()
	}
	b.hostConn.End()
}
