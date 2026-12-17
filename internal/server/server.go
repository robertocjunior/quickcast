package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/robertocjunior/quickcast/internal/config"
	"github.com/robertocjunior/quickcast/internal/room"
)

// Server handles HTTP requests, static assets, short-link routing, and WebRTC signaling.
type Server struct {
	cfg       config.Config
	rooms     *room.Manager
	staticFS  fs.FS
	indexHTML []byte
	logger    *slog.Logger
	version   string
	limiter   *ipRateLimiter
	mux       *http.ServeMux
}

// New constructs a configured HTTP/WebSocket Server.
func New(cfg config.Config, staticFS fs.FS, logger *slog.Logger, version string) (*Server, error) {
	indexHTML, err := fs.ReadFile(staticFS, "index.html")
	if err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}

	s := &Server{
		cfg:       cfg,
		rooms:     room.NewManager(cfg.MaxRooms, cfg.MaxViewers, cfg.HostConnectTTL),
		staticFS:  staticFS,
		indexHTML: versionAssets(indexHTML, staticFS),
		logger:    logger,
		version:   version,
		limiter:   newIPRateLimiter(cfg.CreateRatePerMin, time.Minute),
		mux:       http.NewServeMux(),
	}
	s.registerRoutes()
	return s, nil
}

// StartCleanup periodically removes abandoned rooms whose host never connected.
func (s *Server) StartCleanup(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if removed := s.rooms.CleanupStale(); removed > 0 {
					s.logger.Debug("cleaned up stale rooms", "removed", removed)
				}
				s.limiter.prune(time.Now())
			}
		}
	}()
}

// Handler returns the root HTTP handler with security headers applied.
func (s *Server) Handler() http.Handler {
	return s.withSecurityHeaders(s.mux)
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/config", s.handleConfig)
	s.mux.HandleFunc("POST /api/rooms", s.handleCreateRoom)
	s.mux.HandleFunc("GET /api/rooms/{code}", s.handleGetRoom)
	s.mux.HandleFunc("GET /ws", s.handleWS)

	fileServer := http.StripPrefix("/static/", http.FileServer(http.FS(s.staticFS)))
	s.mux.Handle("GET /static/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		fileServer.ServeHTTP(w, r)
	}))

	s.mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/favicon.svg", http.StatusMovedPermanently)
	})

	s.mux.HandleFunc("GET /", s.handleRootOrShortCode)
}

func (s *Server) withSecurityHeaders(next http.Handler) http.Handler {
	const csp = "default-src 'self'; " +
		"script-src 'self'; " +
		"style-src 'self'; " +
		"img-src 'self' data:; " +
		"media-src 'self' blob:; " +
		"connect-src 'self' ws: wss:; " +
		"font-src 'self'; " +
		"frame-ancestors 'none'; " +
		"base-uri 'self'; " +
		"object-src 'none'"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "display-capture=(self), autoplay=(self), camera=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"version":     s.version,
		"activeRooms": s.rooms.ActiveCount(),
	})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"iceServers": s.cfg.ICEServers,
		"publicUrl":  s.resolveBaseURL(r),
		"maxViewers": s.cfg.MaxViewers,
		"version":    s.version,
	})
}

func (s *Server) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow(clientIP(r), time.Now()) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{
			"error": "Too many sessions created; please wait a moment",
		})
		return
	}

	code, hostToken, createdAt, err := s.rooms.CreateRoom()
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, room.ErrRoomLimitReached) {
			status = http.StatusServiceUnavailable
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}

	shortPath := "/" + code
	shortURL := s.resolveBaseURL(r) + shortPath

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{
		"code":          code,
		"formattedCode": room.FormatCode(code),
		"hostToken":     hostToken,
		"shortPath":     shortPath,
		"shortUrl":      shortURL,
		"createdAt":     createdAt,
	})
}

func (s *Server) handleGetRoom(w http.ResponseWriter, r *http.Request) {
	rawCode := r.PathValue("code")
	code, ok := room.NormalizeCode(rawCode)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Room code must be 9 digits"})
		return
	}
	info, exists := s.rooms.Info(code)
	if !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Session not found or already ended"})
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleRootOrShortCode(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		s.serveIndex(w)
		return
	}

	segment := strings.TrimPrefix(path, "/")
	if strings.Contains(segment, "/") {
		http.NotFound(w, r)
		return
	}

	normalized, ok := room.NormalizeCode(segment)
	if !ok {
		http.NotFound(w, r)
		return
	}

	// Canonicalize formatted codes such as /123-456-789 to /123456789.
	if segment != normalized {
		http.Redirect(w, r, "/"+normalized, http.StatusFound)
		return
	}

	s.serveIndex(w)
}

func (s *Server) serveIndex(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(s.indexHTML)
}

func (s *Server) resolveBaseURL(r *http.Request) string {
	if s.cfg.PublicURL != "" {
		return s.cfg.PublicURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if proto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); proto != "" {
		first := strings.ToLower(strings.TrimSpace(strings.Split(proto, ",")[0]))
		if first == "https" || first == "http" {
			scheme = first
		}
	}
	host := r.Host
	if fwdHost := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); fwdHost != "" {
		host = strings.TrimSpace(strings.Split(fwdHost, ",")[0])
	}
	return scheme + "://" + host
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

type ipRateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	entries map[string][]time.Time
}

func newIPRateLimiter(limit int, window time.Duration) *ipRateLimiter {
	if limit <= 0 {
		limit = 30
	}
	return &ipRateLimiter{
		limit:   limit,
		window:  window,
		entries: make(map[string][]time.Time),
	}
}

func (l *ipRateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	history := l.entries[key]
	kept := history[:0]
	for _, ts := range history {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= l.limit {
		l.entries[key] = kept
		return false
	}
	kept = append(kept, now)
	l.entries[key] = kept
	return true
}

func (l *ipRateLimiter) prune(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()

	cutoff := now.Add(-l.window)
	for key, history := range l.entries {
		kept := history[:0]
		for _, ts := range history {
			if ts.After(cutoff) {
				kept = append(kept, ts)
			}
		}
		if len(kept) == 0 {
			delete(l.entries, key)
		} else {
			l.entries[key] = kept
		}
	}
}
