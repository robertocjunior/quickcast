package winui

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/robertocjunior/quickcast/agent/internal/capture"
	"github.com/robertocjunior/quickcast/agent/internal/config"
)

// Controller is implemented by the agent orchestrator so the tray and local
// Fluent settings UI share a single source of truth.
type Controller interface {
	GetConfig() config.Config
	SaveConfig(cfg config.Config) error
	ListMonitors() []capture.MonitorInfo
	StatusSnapshot() Snapshot
	StartBroadcast() error
	StopBroadcast()
	ToggleMute()
	CopyLink() error
	Quit()
}

// Snapshot represents the current agent broadcast state.
type Snapshot struct {
	Live          bool                `json:"live"`
	Code          string              `json:"code"`
	FormattedCode string              `json:"formattedCode"`
	ShortURL      string              `json:"shortUrl"`
	ViewerCount   int                 `json:"viewerCount"`
	Muted         bool                `json:"muted"`
	AudioStatus   capture.AudioStatus `json:"audioStatus"`
	Version       string              `json:"version"`
}

// SettingsServer hosts a clean Microsoft Fluent configuration page bound strictly
// to 127.0.0.1 with an ephemeral port and per-launch token.
type SettingsServer struct {
	ctrl   Controller
	token  string
	url    string
	server *http.Server
	ln     net.Listener
}

// StartSettingsServer binds a local-only HTTP server for agent configuration.
func StartSettingsServer(ctrl Controller) (*SettingsServer, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	token := hex.EncodeToString(raw)

	ss := &SettingsServer{
		ctrl:  ctrl,
		token: token,
		url:   fmt.Sprintf("http://%s/?token=%s", ln.Addr().String(), token),
		ln:    ln,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", ss.handlePage)
	mux.HandleFunc("GET /api/state", ss.handleGetState)
	mux.HandleFunc("POST /api/config", ss.handleSaveConfig)
	mux.HandleFunc("POST /api/broadcast/start", ss.handleStart)
	mux.HandleFunc("POST /api/broadcast/stop", ss.handleStop)

	ss.server = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		_ = ss.server.Serve(ln)
	}()

	return ss, nil
}

// URL returns the authenticated localhost URL to open in the default browser.
func (s *SettingsServer) URL() string {
	return s.url
}

// Close shuts down the local settings listener.
func (s *SettingsServer) Close() {
	if s.server != nil {
		_ = s.server.Close()
	}
}

func (s *SettingsServer) authorized(r *http.Request) bool {
	tok := r.URL.Query().Get("token")
	if tok == "" {
		tok = r.Header.Get("X-QuickCast-Token")
	}
	return subtle.ConstantTimeCompare([]byte(tok), []byte(s.token)) == 1
}

func (s *SettingsServer) handlePage(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	_, _ = w.Write([]byte(strings.ReplaceAll(settingsHTML, "__TOKEN__", s.token)))
}

func (s *SettingsServer) handleGetState(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"config":   s.ctrl.GetConfig(),
		"monitors": s.ctrl.ListMonitors(),
		"status":   s.ctrl.StatusSnapshot(),
	})
}

func (s *SettingsServer) handleSaveConfig(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}
	var cfg config.Config
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&cfg); err != nil {
		writeErrJSON(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if err := s.ctrl.SaveConfig(cfg); err != nil {
		writeErrJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":     true,
		"config": s.ctrl.GetConfig(),
	})
}

func (s *SettingsServer) handleStart(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}
	if err := s.ctrl.StartBroadcast(); err != nil {
		writeErrJSON(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":     true,
		"status": s.ctrl.StatusSnapshot(),
	})
}

func (s *SettingsServer) handleStop(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		http.Error(w, "Unauthorized", http.StatusForbidden)
		return
	}
	s.ctrl.StopBroadcast()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":     true,
		"status": s.ctrl.StatusSnapshot(),
	})
}

func writeErrJSON(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

const settingsHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light dark">
  <title>QuickCast — Configurações do Agente</title>
  <style>
    :root {
      --bg: #f3f3f3; --surface: #ffffff; --subtle: #fafafa; --text: #1b1b1b; --muted: #5c5c5c;
      --border: rgba(0,0,0,0.09); --border-strong: rgba(0,0,0,0.18); --accent: #0078d4;
      --accent-hover: #106ebe; --danger: #c42b1c; --ok-bg: rgba(15,123,15,0.12); --ok: #0f7b0f;
      --shadow: 0 2px 6px rgba(0,0,0,0.05), 0 10px 24px rgba(0,0,0,0.04);
    }
    @media (prefers-color-scheme: dark) {
      :root {
        --bg: #202020; --surface: #2b2b2b; --subtle: #252525; --text: #f5f5f5; --muted: #b5b5b5;
        --border: rgba(255,255,255,0.09); --border-strong: rgba(255,255,255,0.2); --accent: #4cc2ff;
        --accent-hover: #67ccff; --danger: #ff6b6b; --ok-bg: rgba(108,203,95,0.16); --ok: #6ccb5f;
        --shadow: 0 4px 16px rgba(0,0,0,0.35);
      }
    }
    * { box-sizing: border-box; }
    body {
      margin: 0; font-family: "Segoe UI Variable", "Segoe UI", system-ui, sans-serif;
      background: var(--bg); color: var(--text); font-size: 14px; line-height: 1.45;
      padding: 28px 16px 40px;
    }
    .wrap { max-width: 620px; margin: 0 auto; display: flex; flex-direction: column; gap: 16px; }
    .header { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
    .brand { display: flex; align-items: center; gap: 10px; font-weight: 600; font-size: 18px; }
    .badge { width: 32px; height: 32px; border-radius: 7px; background: var(--accent); color: #fff;
      display: grid; place-items: center; font-weight: 700; }
    .card {
      background: var(--surface); border: 1px solid var(--border); border-radius: 8px;
      padding: 22px; box-shadow: var(--shadow); display: flex; flex-direction: column; gap: 16px;
    }
    .row { display: flex; flex-direction: column; gap: 6px; }
    label { font-weight: 600; font-size: 13px; }
    .hint { color: var(--muted); font-size: 12px; }
    input[type="text"], select {
      height: 38px; padding: 0 11px; border-radius: 4px; border: 1px solid var(--border-strong);
      border-bottom: 2px solid var(--border-strong); background: var(--subtle); color: var(--text);
      font: inherit; outline: none; width: 100%;
    }
    input[type="text"]:focus, select:focus { border-bottom-color: var(--accent); }
    .check-row {
      display: flex; align-items: center; justify-content: space-between; gap: 12px;
      padding: 10px 12px; background: var(--subtle); border: 1px solid var(--border); border-radius: 6px;
    }
    .check-row input { width: 18px; height: 18px; accent-color: var(--accent); cursor: pointer; }
    .actions { display: flex; flex-wrap: wrap; gap: 10px; align-items: center; }
    button {
      height: 36px; padding: 0 16px; border-radius: 4px; border: 1px solid transparent;
      font: inherit; font-weight: 600; cursor: pointer;
    }
    .btn-primary { background: var(--accent); color: #fff; }
    .btn-primary:hover { background: var(--accent-hover); }
    .btn-danger { background: var(--danger); color: #fff; }
    .btn-subtle { background: var(--subtle); color: var(--text); border-color: var(--border-strong); }
    .pill {
      display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 999px;
      font-size: 12px; font-weight: 600; background: var(--ok-bg); color: var(--ok);
    }
    .mono { font-family: "Cascadia Code", Consolas, monospace; }
    .msg { font-size: 13px; font-weight: 500; min-height: 20px; }
  </style>
</head>
<body>
  <div class="wrap">
    <div class="header">
      <div class="brand"><span class="badge">Q</span> QuickCast Agente</div>
      <span class="pill" id="liveBadge">Pronto em segundo plano</span>
    </div>

    <div class="card">
      <div class="row">
        <label for="serverUrl">Endereço do servidor QuickCast (seu DNS)</label>
        <input type="text" id="serverUrl" placeholder="https://cast.seudominio.com">
        <span class="hint">O mesmo DNS onde o QuickCast está rodando no Docker.</span>
      </div>

      <div class="row">
        <label for="monitorIndex">Monitor para transmissão</label>
        <select id="monitorIndex"></select>
      </div>

      <div class="row">
        <label for="quality">Qualidade da transmissão</label>
        <select id="quality">
          <option value="1080p30">Full HD (1080p · 30 fps) — Recomendado</option>
          <option value="1080p60">Alta fluidez (1080p · 60 fps)</option>
          <option value="720p30">Economia de banda (720p · 30 fps)</option>
        </select>
      </div>

      <label class="check-row">
        <span>
          <strong>Ignorar áudio do Discord automaticamente (WASAPI)</strong><br>
          <span class="hint">Exclui toda a árvore de processos do Discord Desktop da captura de áudio da tela inteira.</span>
        </span>
        <input type="checkbox" id="excludeDiscord" checked>
      </label>

      <div class="row">
        <label for="excludeProcesses">Processos ignorados no áudio (separados por vírgula)</label>
        <input type="text" id="excludeProcesses" class="mono" placeholder="Discord.exe, DiscordPTB.exe, DiscordCanary.exe">
      </div>

      <label class="check-row">
        <span>
          <strong>Iniciar automaticamente com o Windows</strong><br>
          <span class="hint">Roda silenciosamente na bandeja do sistema, sem avisos ou popups de atualização.</span>
        </span>
        <input type="checkbox" id="startWithWindows" checked>
      </label>

      <label class="check-row">
        <span>
          <strong>Copiar link encurtado automaticamente ao transmitir</strong>
        </span>
        <input type="checkbox" id="autoCopyLink" checked>
      </label>

      <div class="actions">
        <button type="button" class="btn-primary" id="saveBtn">Salvar configurações</button>
        <button type="button" class="btn-subtle" id="toggleLiveBtn">Iniciar transmissão</button>
      </div>
      <div class="msg" id="statusMsg"></div>
    </div>
  </div>

  <script>
    const TOKEN = "__TOKEN__";
    const headers = { "X-QuickCast-Token": TOKEN, "Content-Type": "application/json" };
    let isLive = false;

    async function loadState() {
      const res = await fetch("/api/state", { headers });
      const data = await res.json();
      const cfg = data.config;
      document.getElementById("serverUrl").value = cfg.serverUrl || "";
      document.getElementById("quality").value = cfg.quality || "1080p30";
      document.getElementById("excludeDiscord").checked = !!cfg.excludeDiscord;
      document.getElementById("excludeProcesses").value = (cfg.excludeProcesses || []).join(", ");
      document.getElementById("startWithWindows").checked = !!cfg.startWithWindows;
      document.getElementById("autoCopyLink").checked = !!cfg.autoCopyLink;

      const sel = document.getElementById("monitorIndex");
      sel.innerHTML = "";
      (data.monitors || []).forEach((m) => {
        const opt = document.createElement("option");
        opt.value = String(m.index);
        opt.textContent = "Monitor " + (m.index + 1) + " — " + m.width + "×" + m.height + (m.primary ? " (Principal)" : "");
        sel.appendChild(opt);
      });
      sel.value = String(cfg.monitorIndex || 0);

      updateStatusUI(data.status);
    }

    function updateStatusUI(st) {
      isLive = !!(st && st.live);
      const badge = document.getElementById("liveBadge");
      const btn = document.getElementById("toggleLiveBtn");
      if (isLive) {
        badge.textContent = "AO VIVO · " + (st.formattedCode || st.code) + " (" + st.viewerCount + " assistindo)";
        btn.textContent = "Encerrar transmissão";
        btn.className = "btn-danger";
      } else {
        badge.textContent = "Pronto em segundo plano";
        btn.textContent = "Iniciar transmissão";
        btn.className = "btn-subtle";
      }
    }

    async function saveConfig() {
      const msg = document.getElementById("statusMsg");
      const procs = document.getElementById("excludeProcesses").value.split(",").map(s => s.trim()).filter(Boolean);
      const payload = {
        serverUrl: document.getElementById("serverUrl").value.trim(),
        monitorIndex: parseInt(document.getElementById("monitorIndex").value, 10) || 0,
        quality: document.getElementById("quality").value,
        excludeDiscord: document.getElementById("excludeDiscord").checked,
        excludeProcesses: procs,
        startWithWindows: document.getElementById("startWithWindows").checked,
        autoCopyLink: document.getElementById("autoCopyLink").checked
      };
      const res = await fetch("/api/config", { method: "POST", headers, body: JSON.stringify(payload) });
      const data = await res.json();
      if (!res.ok) {
        msg.textContent = "Erro: " + (data.error || "falha ao salvar");
        return false;
      }
      msg.textContent = "Configurações salvas.";
      return true;
    }

    document.getElementById("saveBtn").addEventListener("click", saveConfig);
    document.getElementById("toggleLiveBtn").addEventListener("click", async () => {
      const msg = document.getElementById("statusMsg");
      if (!isLive) {
        const ok = await saveConfig();
        if (!ok) return;
        const res = await fetch("/api/broadcast/start", { method: "POST", headers });
        const data = await res.json();
        if (!res.ok) {
          msg.textContent = "Erro ao transmitir: " + (data.error || "verifique o servidor");
          return;
        }
        updateStatusUI(data.status);
        msg.textContent = "Transmitindo! Link copiado: " + (data.status.shortUrl || "");
      } else {
        const res = await fetch("/api/broadcast/stop", { method: "POST", headers });
        const data = await res.json();
        updateStatusUI(data.status);
        msg.textContent = "Transmissão encerrada.";
      }
    });

    loadState();
  </script>
</body>
</html>`
