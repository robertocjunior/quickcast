package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("LISTEN_ADDR", "")
	t.Setenv("DOMAIN", "")
	t.Setenv("PUBLIC_URL", "")
	t.Setenv("MAX_ROOMS", "")
	t.Setenv("MAX_VIEWERS", "")
	t.Setenv("STUN_URLS", "")
	t.Setenv("TURN_URL", "")
	t.Setenv("ICE_SERVERS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q, want :8080", cfg.Addr)
	}
	if cfg.MaxRooms != 100 || cfg.MaxViewers != 16 {
		t.Fatalf("unexpected limits: rooms=%d viewers=%d", cfg.MaxRooms, cfg.MaxViewers)
	}
	if len(cfg.ICEServers) != 1 || len(cfg.ICEServers[0].URLs) != 2 {
		t.Fatalf("unexpected default ICE servers: %+v", cfg.ICEServers)
	}
}

func TestLoadDomainAndTurn(t *testing.T) {
	t.Setenv("DOMAIN", "cast.example.com")
	t.Setenv("PUBLIC_URL", "")
	t.Setenv("TURN_URL", "turn:turn.example.com:3478")
	t.Setenv("TURN_USERNAME", "user1")
	t.Setenv("TURN_CREDENTIAL", "secret1")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.PublicURL != "https://cast.example.com" {
		t.Fatalf("PublicURL = %q, want https://cast.example.com", cfg.PublicURL)
	}
	if len(cfg.ICEServers) != 2 {
		t.Fatalf("expected STUN + TURN servers, got %d", len(cfg.ICEServers))
	}
	if cfg.ICEServers[1].Username != "user1" || cfg.ICEServers[1].Credential != "secret1" {
		t.Fatalf("unexpected TURN credentials: %+v", cfg.ICEServers[1])
	}
}

func TestLoadInvalidValues(t *testing.T) {
	t.Setenv("PUBLIC_URL", "ftp://bad.example.com")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-http PUBLIC_URL")
	}

	t.Setenv("PUBLIC_URL", "")
	t.Setenv("ICE_SERVERS", "{not valid json")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid ICE_SERVERS JSON")
	}
}
