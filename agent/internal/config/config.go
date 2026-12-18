package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Config stores persistent settings for the QuickCast Windows desktop agent.
// There is intentionally no auto-update check or nagging configuration.
type Config struct {
	ServerURL        string   `json:"serverUrl"`
	MonitorIndex     int      `json:"monitorIndex"`
	Quality          string   `json:"quality"` // 1080p30 | 1080p60 | 720p30
	ExcludeDiscord   bool     `json:"excludeDiscord"`
	ExcludeProcesses []string `json:"excludeProcesses"`
	AutoCopyLink     bool     `json:"autoCopyLink"`
	StartWithWindows bool     `json:"startWithWindows"`
}

// DefaultServerURL is the QuickCast server preset on a fresh install. Users can
// change it in the installer or in the tray settings. Builds can override it:
//
//	go build -ldflags "-X github.com/robertocjunior/quickcast/agent/internal/config.DefaultServerURL=https://cast.example.com"
var DefaultServerURL = "https://cast.rbcj.com.br"

// DefaultExcludeProcesses are excluded from Windows WASAPI loopback audio by default.
var DefaultExcludeProcesses = []string{
	"Discord.exe",
	"DiscordPTB.exe",
	"DiscordCanary.exe",
}

// Default returns sensible defaults tailored for background tray operation.
func Default() Config {
	procs := make([]string, len(DefaultExcludeProcesses))
	copy(procs, DefaultExcludeProcesses)
	return Config{
		ServerURL:        DefaultServerURL,
		MonitorIndex:     0,
		Quality:          "1080p30",
		ExcludeDiscord:   true,
		ExcludeProcesses: procs,
		AutoCopyLink:     true,
		StartWithWindows: true,
	}
}

// DefaultPath returns the per-user config file location (%AppData%\QuickCast\config.json on Windows).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(dir, "QuickCast", "config.json"), nil
}

// NormalizeServerURL cleans and validates a user-supplied server URL or bare DNS hostname.
func NormalizeServerURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", fmt.Errorf("invalid server URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("server URL must use http or https")
	}
	if u.Host == "" {
		return "", errors.New("server URL must include a host")
	}
	u.Path = strings.TrimRight(u.Path, "/")
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

// NormalizeQuality ensures Quality is one of the supported presets.
func NormalizeQuality(q string) string {
	switch strings.TrimSpace(strings.ToLower(q)) {
	case "1080p60", "720p30", "1080p30":
		return strings.TrimSpace(strings.ToLower(q))
	default:
		return "1080p30"
	}
}

// Sanitize cleans all fields and applies safe defaults.
func (c Config) Sanitize() (Config, error) {
	normURL, err := NormalizeServerURL(c.ServerURL)
	if err != nil {
		return Config{}, err
	}
	c.ServerURL = normURL
	c.Quality = NormalizeQuality(c.Quality)
	if c.MonitorIndex < 0 {
		c.MonitorIndex = 0
	}

	var procs []string
	seen := make(map[string]struct{})
	for _, p := range c.ExcludeProcesses {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		key := strings.ToLower(p)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		procs = append(procs, p)
	}
	if len(procs) == 0 {
		procs = append([]string(nil), DefaultExcludeProcesses...)
	}
	c.ExcludeProcesses = procs
	return c, nil
}

// Load reads config from disk, returning Default() if the file does not exist yet.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Config{}, err
	}
	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg.Sanitize()
}

// Save writes config atomically with user-only permissions.
func Save(path string, cfg Config) error {
	clean, err := cfg.Sanitize()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(clean, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		// On Windows os.Rename fails if target exists in some cases; fall back to direct overwrite.
		_ = os.Remove(tmp)
		return os.WriteFile(path, data, 0o600)
	}
	return nil
}
