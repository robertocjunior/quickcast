package winui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/robertocjunior/quickcast/agent/internal/capture"
	"github.com/robertocjunior/quickcast/agent/internal/config"
)

type fakeController struct {
	cfg  config.Config
	live bool
}

func (f *fakeController) GetConfig() config.Config { return f.cfg }
func (f *fakeController) SaveConfig(c config.Config) error {
	clean, err := c.Sanitize()
	if err != nil {
		return err
	}
	f.cfg = clean
	return nil
}
func (f *fakeController) ListMonitors() []capture.MonitorInfo { return capture.EnumMonitors() }
func (f *fakeController) StatusSnapshot() Snapshot            { return Snapshot{Live: f.live} }
func (f *fakeController) StartBroadcast() error               { f.live = true; return nil }
func (f *fakeController) StopBroadcast()                      { f.live = false }
func (f *fakeController) ToggleMute()                         {}
func (f *fakeController) CopyLink() error                     { return nil }
func (f *fakeController) Quit()                               {}

func TestSettingsServerAuthAndSave(t *testing.T) {
	fc := &fakeController{cfg: config.Default()}
	ss, err := StartSettingsServer(fc)
	if err != nil {
		t.Fatalf("StartSettingsServer error: %v", err)
	}
	defer ss.Close()

	base := strings.Split(ss.URL(), "?")[0]

	// Unauthenticated request rejected.
	resp, err := http.Get(base + "api/state")
	if err != nil {
		t.Fatalf("GET unauth error: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for unauth request, got %d", resp.StatusCode)
	}

	// Authenticated save succeeds.
	body, _ := json.Marshal(config.Config{
		ServerURL:        "cast.example.com",
		Quality:          "1080p60",
		ExcludeDiscord:   true,
		ExcludeProcesses: []string{"Discord.exe"},
		StartWithWindows: true,
		AutoCopyLink:     true,
	})
	req, _ := http.NewRequest(http.MethodPost, base+"api/config", bytes.NewReader(body))
	req.Header.Set("X-QuickCast-Token", ss.token)
	req.Header.Set("Content-Type", "application/json")
	saveResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/config error: %v", err)
	}
	saveResp.Body.Close()
	if saveResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/config status = %d, want 200", saveResp.StatusCode)
	}
	if fc.cfg.ServerURL != "https://cast.example.com" || fc.cfg.Quality != "1080p60" {
		t.Fatalf("config not saved as expected: %+v", fc.cfg)
	}
}
