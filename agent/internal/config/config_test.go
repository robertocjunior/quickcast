package config

import (
	"path/filepath"
	"testing"
)

func TestNormalizeServerURL(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"", "", false},
		{"cast.example.com", "https://cast.example.com", false},
		{"https://cast.example.com/", "https://cast.example.com", false},
		{"http://127.0.0.1:8080/", "http://127.0.0.1:8080", false},
		{"ftp://bad.example.com", "", true},
	}
	for _, tc := range tests {
		got, err := NormalizeServerURL(tc.in)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("NormalizeServerURL(%q) = (%q, %v), want (%q, err=%v)", tc.in, got, err, tc.want, tc.wantErr)
		}
	}
}

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "QuickCast", "config.json")

	// Missing file returns defaults.
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file error: %v", err)
	}
	if !cfg.ExcludeDiscord || cfg.Quality != "1080p30" || cfg.ServerURL != DefaultServerURL {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}

	cfg.ServerURL = "cast.example.com/"
	cfg.Quality = "1080p60"
	cfg.MonitorIndex = 1
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}
	if reloaded.ServerURL != "https://cast.example.com" || reloaded.Quality != "1080p60" || reloaded.MonitorIndex != 1 {
		t.Fatalf("unexpected reloaded config: %+v", reloaded)
	}
}
