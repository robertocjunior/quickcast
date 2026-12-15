package main

import (
	"encoding/json"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// approver decides which web origins may listen to the PC audio. Browsers set
// the Origin header themselves, so a page cannot pretend to be another site.
type approver struct {
	mu      sync.Mutex
	path    string
	allowed []string
	denied  map[string]bool // only for this run
	ask     func(origin string) bool
}

func newApprover(path string, preset []string, ask func(string) bool) *approver {
	a := &approver{path: path, denied: map[string]bool{}, ask: ask}
	if path != "" {
		if raw, err := os.ReadFile(path); err == nil {
			if err := json.Unmarshal(raw, &a.allowed); err != nil {
				log.Printf("ignorando %s: %v", path, err)
			}
		}
	}
	for _, origin := range preset {
		a.allowed = append(a.allowed, strings.ToLower(strings.TrimRight(origin, "/")))
	}
	return a
}

// validOrigin accepts secure origins, plus plain HTTP on the local machine.
func validOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	}
	return false
}

// approve asks the user about an unknown origin. The lock is held while the
// dialog is open so a page cannot stack up several of them.
func (a *approver) approve(origin string) bool {
	origin = strings.ToLower(origin)
	a.mu.Lock()
	defer a.mu.Unlock()

	if slices.Contains(a.allowed, origin) {
		return true
	}
	if a.denied[origin] {
		return false
	}
	if !a.ask(origin) {
		a.denied[origin] = true
		return false
	}
	a.allowed = append(a.allowed, origin)
	if err := a.save(); err != nil {
		log.Printf("não foi possível salvar a permissão: %v", err)
	}
	return true
}

func (a *approver) save() error {
	if a.path == "" {
		return nil
	}
	raw, err := json.MarshalIndent(a.allowed, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(a.path, raw, 0o600)
}
