package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// ICEServer represents a WebRTC STUN or TURN server sent to browser clients.
type ICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Addr             string
	PublicURL        string
	Domain           string
	AllowedOrigins   []string
	ICEServers       []ICEServer
	MaxRooms         int
	MaxViewers       int
	MaxMessageBytes  int64
	HostConnectTTL   time.Duration
	CreateRatePerMin int
}

// Load reads configuration from environment variables with safe defaults.
func Load() (Config, error) {
	port := envOrDefault("PORT", "8080")
	addr := envOrDefault("LISTEN_ADDR", ":"+port)

	domain := strings.TrimSpace(os.Getenv("DOMAIN"))
	publicURL := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_URL")), "/")
	if publicURL == "" && domain != "" {
		if strings.HasPrefix(domain, "http://") || strings.HasPrefix(domain, "https://") {
			publicURL = strings.TrimRight(domain, "/")
		} else {
			publicURL = "https://" + strings.TrimRight(domain, "/")
		}
	}

	if publicURL != "" {
		u, err := url.Parse(publicURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return Config{}, fmt.Errorf("invalid PUBLIC_URL or DOMAIN: %q", publicURL)
		}
		if domain == "" {
			domain = u.Host
		}
	}

	maxRooms, err := envInt("MAX_ROOMS", 100, 1, 10000)
	if err != nil {
		return Config{}, err
	}
	maxViewers, err := envInt("MAX_VIEWERS", 16, 1, 200)
	if err != nil {
		return Config{}, err
	}
	ratePerMin, err := envInt("CREATE_RATE_PER_MIN", 30, 1, 1000)
	if err != nil {
		return Config{}, err
	}

	iceServers, err := loadICEServers()
	if err != nil {
		return Config{}, err
	}

	var allowedOrigins []string
	if raw := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS")); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			if trimmed := strings.TrimRight(strings.TrimSpace(item), "/"); trimmed != "" {
				allowedOrigins = append(allowedOrigins, trimmed)
			}
		}
	}

	return Config{
		Addr:             addr,
		PublicURL:        publicURL,
		Domain:           domain,
		AllowedOrigins:   allowedOrigins,
		ICEServers:       iceServers,
		MaxRooms:         maxRooms,
		MaxViewers:       maxViewers,
		MaxMessageBytes:  64 * 1024, // 64 KiB for SDP + ICE payloads
		HostConnectTTL:   45 * time.Second,
		CreateRatePerMin: ratePerMin,
	}, nil
}

func loadICEServers() ([]ICEServer, error) {
	if rawJSON := strings.TrimSpace(os.Getenv("ICE_SERVERS")); rawJSON != "" {
		var servers []ICEServer
		if err := json.Unmarshal([]byte(rawJSON), &servers); err != nil {
			return nil, fmt.Errorf("invalid ICE_SERVERS JSON: %w", err)
		}
		return servers, nil
	}

	var servers []ICEServer
	stunEnv := envOrDefault("STUN_URLS", "stun:stun.l.google.com:19302,stun:stun1.l.google.com:19302")
	var stunURLs []string
	for _, s := range strings.Split(stunEnv, ",") {
		if trimmed := strings.TrimSpace(s); trimmed != "" {
			stunURLs = append(stunURLs, trimmed)
		}
	}
	if len(stunURLs) > 0 {
		servers = append(servers, ICEServer{URLs: stunURLs})
	}

	if turnURL := strings.TrimSpace(os.Getenv("TURN_URL")); turnURL != "" {
		var urls []string
		for _, u := range strings.Split(turnURL, ",") {
			if trimmed := strings.TrimSpace(u); trimmed != "" {
				urls = append(urls, trimmed)
			}
		}
		if len(urls) > 0 {
			servers = append(servers, ICEServer{
				URLs:       urls,
				Username:   strings.TrimSpace(os.Getenv("TURN_USERNAME")),
				Credential: strings.TrimSpace(os.Getenv("TURN_CREDENTIAL")),
			})
		}
	}

	return servers, nil
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback, minVal, maxVal int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	if val < minVal || val > maxVal {
		return 0, fmt.Errorf("%s must be between %d and %d", key, minVal, maxVal)
	}
	return val, nil
}
