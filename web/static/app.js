(() => {
  "use strict";

  const rate = window.QuickCastRate;

  const I18N = {
    "pt-BR": {
      pageTitle: "QuickCast — Compartilhamento de tela",
      live: "AO VIVO",
      insecureContextWarning: "A captura de tela exige HTTPS (ou localhost). Acesse usando seu domínio seguro.",
      heroEyebrow: "P2P · WebRTC · sem cadastro",
      heroTitle: "Compartilhe sua tela",
      heroTitleAccent: "em segundos",
      advancedOptions: "Opções da transmissão",
      audioShortIsolated: "Áudio da janela/aba",
      audioShortHelper: "Todo o PC (sem Discord)",
      audioShortSystem: "Áudio do sistema",
      audioShortOff: "Sem áudio",
      contentShortMotion: "Prioriza fluidez",
      contentShortDetail: "Prioriza nitidez",
      uploadShort: "até {n} Mbps",
      exitFullscreen: "Sair da tela cheia",
      volume: "Volume",
      shortcutsHint: "Atalhos: F tela cheia · M silenciar · ↑ ↓ volume · duplo clique para tela cheia",
      heroSubtitle: "Transmissão direta ponto a ponto via WebRTC com link curto exclusivo de 9 dígitos. Sem instalações ou contas.",
      shareCardTitle: "Transmitir tela",
      shareCardDesc: "Gere um código de 9 dígitos e um link encurtado para compartilhar sua tela ou janela.",
      qualityLabel: "Qualidade da transmissão",
      qualityBalanced: "Full HD (1080p · 30 fps) — Recomendado",
      qualitySmooth: "Alta fluidez (1080p · 60 fps)",
      qualityLite: "Economia de banda (720p · 30 fps)",
      audioModeLabel: "Áudio da transmissão",
      contentLabel: "Tipo de conteúdo",
      contentMotion: "Jogo ou vídeo (prioriza fluidez)",
      contentDetail: "Texto ou código (prioriza nitidez)",
      uploadLabel: "Limite de upload",
      uploadAuto: "Automático — Recomendado",
      uploadHint: "Total dividido entre todos que assistem. Se sua internet engasgar, escolha cerca de 70% do seu upload.",
      audioModeIsolated: "Somente janela ou aba (ignora Discord/calls)",
      audioModeHelper: "Todo o PC, menos o Discord (requer QuickCast Audio)",
      audioModeSystem: "Áudio completo do sistema (tela inteira)",
      audioModeOff: "Sem áudio",
      audioModeHint: "Ao compartilhar uma Janela ou Aba, apenas o som dela é enviado (o Discord fica de fora).",
      helperHint: "Abra o QuickCast Audio no Windows 11 antes de transmitir. Ele captura todos os sons, menos o Discord.",
      helperDownload: "Baixar QuickCast Audio",
      helperConnecting: "Procurando o QuickCast Audio...",
      helperPending: "Confirme a permissão na janela do QuickCast Audio",
      helperMissing: "Sem áudio — abra o QuickCast Audio neste PC",
      helperDenied: "Sem áudio — permissão negada; reabra o QuickCast Audio",
      helperError: "Sem áudio — falha na captura; veja a janela do QuickCast Audio",
      helperLive: "Áudio ativo (sem Discord)",
      startShare: "Iniciar transmissão",
      muteAudio: "Silenciar áudio",
      unmuteAudio: "Ativar áudio",
      audioActive: "Áudio ativo",
      audioMuted: "Áudio silenciado",
      audioNotCaptured: "Sem áudio — escolha uma Janela/Aba com som ou ative \"Áudio completo do sistema\"",
      watchCardTitle: "Assistir transmissão",
      watchCardDesc: "Digite o código de 9 dígitos ou cole o link curto recebido do apresentador.",
      codeLabel: "Código de 9 dígitos",
      codeHint: "Você também pode colar o link completo diretamente aqui.",
      watchNow: "Entrar na transmissão",
      trustEncrypted: "Criptografia ponta a ponta WebRTC (DTLS-SRTP)",
      trustShortLink: "Link único de 9 dígitos descartável",
      trustLowLatency: "Baixa latência direto no navegador",
      broadcasting: "Transmitindo",
      switchScreen: "Trocar tela",
      pauseVideo: "Pausar",
      resumeVideo: "Retomar",
      stopShare: "Encerrar",
      sessionCode: "Código da sessão (9 dígitos)",
      copyCode: "Copiar código",
      shortLinkLabel: "Link único encurtado",
      copyLink: "Copiar link",
      videoPaused: "Vídeo pausado",
      connecting: "Conectando...",
      connectedLive: "Ao vivo",
      ended: "Encerrada",
      mute: "Silenciar",
      unmute: "Ativar áudio",
      fitFill: "Preencher",
      fitContain: "Ajustar",
      pip: "Miniatura",
      fullscreen: "Tela cheia",
      leave: "Sair",
      clickToUnmute: "Clique para ativar o áudio da transmissão",
      connectingTitle: "Conectando à transmissão...",
      connectingDesc: "Estabelecendo canal seguro WebRTC com o apresentador.",
      retry: "Tentar novamente",
      backHome: "Voltar ao início",
      invalidCode: "Informe um código válido com exatamente 9 dígitos.",
      copiedLink: "Link encurtado copiado!",
      copiedCode: "Código de 9 dígitos copiado!",
      viewersZero: "0 assistindo",
      viewersOne: "1 assistindo",
      viewersMany: "{n} assistindo",
      errNotFoundTitle: "Transmissão não encontrada",
      errNotFoundDesc: "Verifique o código de 9 dígitos ou confirme se o apresentador ainda está ao vivo.",
      errFullTitle: "Sala lotada",
      errFullDesc: "Esta transmissão atingiu o limite máximo de espectadores simultâneos.",
      errEndedTitle: "Transmissão encerrada",
      errEndedDesc: "O apresentador finalizou o compartilhamento de tela.",
      errConnTitle: "Não foi possível conectar",
      errConnDesc: "A conexão WebRTC ou o sinalizador foi interrompido. Tente novamente.",
      errScreenDenied: "Compartilhamento de tela cancelado ou não permitido pelo navegador.",
      errUnsupported: "Seu navegador não suporta captura de tela via WebRTC neste contexto.",
      screenSwitched: "Tela alterada com sucesso."
    },
    "en": {
      pageTitle: "QuickCast — Screen Sharing",
      live: "LIVE",
      insecureContextWarning: "Screen capture requires HTTPS (or localhost). Open this app through your secure domain.",
      heroEyebrow: "P2P · WebRTC · no sign-up",
      heroTitle: "Share your screen",
      heroTitleAccent: "in seconds",
      advancedOptions: "Stream options",
      audioShortIsolated: "Window/tab audio",
      audioShortHelper: "Whole PC (no Discord)",
      audioShortSystem: "System audio",
      audioShortOff: "No audio",
      contentShortMotion: "Favors smoothness",
      contentShortDetail: "Favors sharpness",
      uploadShort: "up to {n} Mbps",
      exitFullscreen: "Exit fullscreen",
      volume: "Volume",
      shortcutsHint: "Shortcuts: F fullscreen · M mute · ↑ ↓ volume · double-click for fullscreen",
      heroSubtitle: "Direct peer-to-peer WebRTC screen sharing with a unique 9-digit short link. No installs or accounts.",
      shareCardTitle: "Share screen",
      shareCardDesc: "Generate a 9-digit code and shortened link to broadcast your screen or window.",
      qualityLabel: "Stream quality",
      qualityBalanced: "Full HD (1080p · 30 fps) — Recommended",
      qualitySmooth: "High smoothness (1080p · 60 fps)",
      qualityLite: "Low bandwidth (720p · 30 fps)",
      audioModeLabel: "Stream audio",
      contentLabel: "Content type",
      contentMotion: "Game or video (favors smoothness)",
      contentDetail: "Text or code (favors sharpness)",
      uploadLabel: "Upload limit",
      uploadAuto: "Automatic — Recommended",
      uploadHint: "Total shared by everyone watching. If your connection chokes, pick about 70% of your upload speed.",
      audioModeIsolated: "Window or tab only (excludes Discord/calls)",
      audioModeHelper: "Whole PC except Discord (requires QuickCast Audio)",
      audioModeSystem: "Full system audio (entire screen)",
      audioModeOff: "No audio",
      audioModeHint: "When sharing a Window or Tab, only its audio is sent (Discord stays excluded).",
      helperHint: "Open QuickCast Audio on Windows 11 before sharing. It captures every sound except Discord.",
      helperDownload: "Download QuickCast Audio",
      helperConnecting: "Looking for QuickCast Audio...",
      helperPending: "Confirm the permission in the QuickCast Audio window",
      helperMissing: "No audio — open QuickCast Audio on this PC",
      helperDenied: "No audio — permission denied; reopen QuickCast Audio",
      helperError: "No audio — capture failed; check the QuickCast Audio window",
      helperLive: "Audio live (no Discord)",
      startShare: "Start sharing",
      muteAudio: "Mute audio",
      unmuteAudio: "Unmute audio",
      audioActive: "Audio live",
      audioMuted: "Audio muted",
      audioNotCaptured: "No audio — pick a Window/Tab with audio or enable \"Full system audio\"",
      watchCardTitle: "Watch broadcast",
      watchCardDesc: "Enter the 9-digit code or paste the short link from the presenter.",
      codeLabel: "9-digit code",
      codeHint: "You can also paste the full short link right here.",
      watchNow: "Join broadcast",
      trustEncrypted: "End-to-end WebRTC encryption (DTLS-SRTP)",
      trustShortLink: "Disposable unique 9-digit link",
      trustLowLatency: "Low-latency right in your browser",
      broadcasting: "Broadcasting",
      switchScreen: "Switch screen",
      pauseVideo: "Pause",
      resumeVideo: "Resume",
      stopShare: "End",
      sessionCode: "Session code (9 digits)",
      copyCode: "Copy code",
      shortLinkLabel: "Unique short link",
      copyLink: "Copy link",
      videoPaused: "Video paused",
      connecting: "Connecting...",
      connectedLive: "Live",
      ended: "Ended",
      mute: "Mute",
      unmute: "Unmute",
      fitFill: "Fill",
      fitContain: "Fit",
      pip: "PiP",
      fullscreen: "Fullscreen",
      leave: "Leave",
      clickToUnmute: "Click to unmute stream audio",
      connectingTitle: "Connecting to broadcast...",
      connectingDesc: "Establishing a secure WebRTC peer connection with the presenter.",
      retry: "Retry",
      backHome: "Back to home",
      invalidCode: "Please enter a valid 9-digit code.",
      copiedLink: "Short link copied!",
      copiedCode: "9-digit code copied!",
      viewersZero: "0 watching",
      viewersOne: "1 watching",
      viewersMany: "{n} watching",
      errNotFoundTitle: "Broadcast not found",
      errNotFoundDesc: "Check the 9-digit code or verify that the presenter is still live.",
      errFullTitle: "Room is full",
      errFullDesc: "This broadcast has reached the maximum number of simultaneous viewers.",
      errEndedTitle: "Broadcast ended",
      errEndedDesc: "The presenter stopped sharing their screen.",
      errConnTitle: "Connection failed",
      errConnDesc: "The WebRTC or signaling connection was interrupted. Please try again.",
      errScreenDenied: "Screen sharing was cancelled or blocked by the browser.",
      errUnsupported: "Your browser does not support WebRTC screen capture in this context.",
      screenSwitched: "Shared screen updated."
    }
  };

  const QUALITY_PRESETS = {
    "1080p30": { width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 30, max: 30 } },
    "1080p60": { width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 60, max: 60 } },
    "720p30":  { width: { ideal: 1280 }, height: { ideal: 720 }, frameRate: { ideal: 30, max: 30 } }
  };

  const RATE_INTERVAL_MS = 2000;

  const HELPER_STATUS_KEYS = {
    connecting: "helperConnecting",
    pending: "helperPending",
    missing: "helperMissing",
    denied: "helperDenied",
    error: "helperError",
    live: "helperLive"
  };

  const state = {
    lang: "pt-BR",
    config: {
      iceServers: [{ urls: ["stun:stun.l.google.com:19302", "stun:stun1.l.google.com:19302"] }],
      publicUrl: window.location.origin
    },
    mode: "home", // home | host | viewer
    ws: null,
    roomCode: "",
    hostToken: "",
    shortUrl: "",
    localStream: null,
    videoPaused: false,
    hostAudioMuted: false,
    hostPeers: new Map(), // peerId -> { pc, pendingCandidates, remoteDescSet, net }
    hostCodecs: null, // video codecs in order of preference
    hostBudget: 0, // upload budget in bps, shared by all viewers
    hostRateTimerId: null,
    hostNetText: "",
    helperAudio: null,
    helperStatus: "",
    hostStartTs: 0,
    hostTimerId: null,
    viewerPC: null,
    viewerRemoteStream: null,
    viewerUserMuted: false,
    viewerPendingCandidates: [],
    viewerRemoteDescSet: false,
    viewerStatsTimerId: null,
    viewerEnded: false,
    viewerVolume: 1,
    controlsTimerId: null,
    toastTimerId: null
  };

  const el = {
    brandLink: document.getElementById("brandLink"),
    topbarLivePill: document.getElementById("topbarLivePill"),
    topbarCode: document.getElementById("topbarCode"),
    langToggle: document.getElementById("langToggle"),
    langLabel: document.getElementById("langLabel"),
    themeToggle: document.getElementById("themeToggle"),
    insecureBanner: document.getElementById("insecureBanner"),

    viewHome: document.getElementById("viewHome"),
    viewHost: document.getElementById("viewHost"),
    viewViewer: document.getElementById("viewViewer"),

    qualitySelect: document.getElementById("qualitySelect"),
    contentSelect: document.getElementById("contentSelect"),
    uploadSelect: document.getElementById("uploadSelect"),
    audioModeSelect: document.getElementById("audioModeSelect"),
    audioModeHint: document.getElementById("audioModeHint"),
    advancedOptions: document.getElementById("advancedOptions"),
    shareSummary: document.getElementById("shareSummary"),
    helperHint: document.getElementById("helperHint"),
    startShareBtn: document.getElementById("startShareBtn"),

    joinForm: document.getElementById("joinForm"),
    codeInput: document.getElementById("codeInput"),
    codeError: document.getElementById("codeError"),

    hostViewerCount: document.getElementById("hostViewerCount"),
    hostTimer: document.getElementById("hostTimer"),
    hostAudioBadge: document.getElementById("hostAudioBadge"),
    hostMuteAudioBtn: document.getElementById("hostMuteAudioBtn"),
    hostMuteAudioLabel: document.getElementById("hostMuteAudioLabel"),
    switchScreenBtn: document.getElementById("switchScreenBtn"),
    pauseVideoBtn: document.getElementById("pauseVideoBtn"),
    pauseVideoLabel: document.getElementById("pauseVideoLabel"),
    stopShareBtn: document.getElementById("stopShareBtn"),
    hostCodeDisplay: document.getElementById("hostCodeDisplay"),
    copyCodeBtn: document.getElementById("copyCodeBtn"),
    hostShortLink: document.getElementById("hostShortLink"),
    copyLinkBtn: document.getElementById("copyLinkBtn"),
    localPreview: document.getElementById("localPreview"),
    hostStreamMeta: document.getElementById("hostStreamMeta"),
    hostPausedBadge: document.getElementById("hostPausedBadge"),

    viewerShell: document.getElementById("viewerShell"),
    viewerStage: document.getElementById("viewerStage"),
    viewerStatusPill: document.getElementById("viewerStatusPill"),
    viewerLiveDot: document.getElementById("viewerLiveDot"),
    viewerStatusText: document.getElementById("viewerStatusText"),
    viewerCodeBadge: document.getElementById("viewerCodeBadge"),
    viewerStats: document.getElementById("viewerStats"),
    viewerControls: document.getElementById("viewerControls"),
    viewerVolumeGroup: document.getElementById("viewerVolumeGroup"),
    viewerVolume: document.getElementById("viewerVolume"),
    viewerMuteBtn: document.getElementById("viewerMuteBtn"),
    viewerMuteLabel: document.getElementById("viewerMuteLabel"),
    viewerFitBtn: document.getElementById("viewerFitBtn"),
    viewerFitLabel: document.getElementById("viewerFitLabel"),
    viewerPipBtn: document.getElementById("viewerPipBtn"),
    viewerFullscreenBtn: document.getElementById("viewerFullscreenBtn"),
    viewerFullscreenLabel: document.getElementById("viewerFullscreenLabel"),
    viewerLeaveBtn: document.getElementById("viewerLeaveBtn"),
    remoteVideo: document.getElementById("remoteVideo"),
    unmutePrompt: document.getElementById("unmutePrompt"),
    viewerOverlay: document.getElementById("viewerOverlay"),
    viewerSpinner: document.getElementById("viewerSpinner"),
    viewerOverlayIcon: document.getElementById("viewerOverlayIcon"),
    viewerOverlayTitle: document.getElementById("viewerOverlayTitle"),
    viewerOverlayDesc: document.getElementById("viewerOverlayDesc"),
    viewerOverlayActions: document.getElementById("viewerOverlayActions"),
    viewerRetryBtn: document.getElementById("viewerRetryBtn"),
    viewerHomeBtn: document.getElementById("viewerHomeBtn"),

    toast: document.getElementById("toast")
  };

  function t(key, vars = {}) {
    const dict = I18N[state.lang] || I18N["pt-BR"];
    let str = dict[key] || I18N["pt-BR"][key] || key;
    for (const [k, v] of Object.entries(vars)) {
      str = str.replace(`{${k}}`, String(v));
    }
    return str;
  }

  function applyI18n() {
    document.documentElement.lang = state.lang;
    document.title = t("pageTitle");
    el.langLabel.textContent = state.lang === "pt-BR" ? "PT-BR" : "EN";
    document.querySelectorAll("[data-i18n]").forEach((node) => {
      const key = node.getAttribute("data-i18n");
      if (key) node.textContent = t(key);
    });
    updateViewerCountText(state.hostPeers.size);
    updatePauseButtonUI();
    updateHostAudioUI();
    updateMuteButtonUI();
    updateFitButtonUI();
    updateFullscreenUI();
    updateShareSummary();
    el.viewerVolume.setAttribute("aria-label", t("volume"));
  }

  function initTheme() {
    const saved = localStorage.getItem("qc_theme");
    const prefersDark = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches;
    const theme = saved || (prefersDark ? "dark" : "light");
    document.documentElement.dataset.theme = theme;
  }

  function toggleTheme() {
    const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    localStorage.setItem("qc_theme", next);
  }

  function initLang() {
    const saved = localStorage.getItem("qc_lang");
    if (saved && I18N[saved]) {
      state.lang = saved;
    } else if (navigator.language && !navigator.language.toLowerCase().startsWith("pt")) {
      state.lang = "en";
    }
    applyI18n();
  }

  function toggleLang() {
    state.lang = state.lang === "pt-BR" ? "en" : "pt-BR";
    localStorage.setItem("qc_lang", state.lang);
    applyI18n();
  }

  function showToast(message) {
    el.toast.textContent = message;
    el.toast.hidden = false;
    clearTimeout(state.toastTimerId);
    state.toastTimerId = setTimeout(() => {
      el.toast.hidden = true;
    }, 2600);
  }

  function extractCode(raw) {
    if (!raw) return "";
    const trimmed = raw.trim();
    // If user pasted a URL containing a 9-digit segment, extract it first.
    const urlMatch = trimmed.match(/\/(\d{3}[-\s]?\d{3}[-\s]?\d{3})(?:[/?#]|$)/);
    if (urlMatch) {
      return urlMatch[1].replace(/\D/g, "");
    }
    const digits = trimmed.replace(/\D/g, "");
    return digits.slice(0, 9);
  }

  function formatCode(digits) {
    const clean = digits.replace(/\D/g, "").slice(0, 9);
    const parts = [];
    for (let i = 0; i < clean.length; i += 3) {
      parts.push(clean.slice(i, i + 3));
    }
    return parts.join(" ");
  }

  function wsURL() {
    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    return `${proto}//${window.location.host}/ws`;
  }

  async function loadConfig() {
    try {
      const res = await fetch("/api/config", { cache: "no-store" });
      if (!res.ok) return;
      const data = await res.json();
      if (Array.isArray(data.iceServers) && data.iceServers.length > 0) {
        state.config.iceServers = data.iceServers;
      }
      if (data.publicUrl) {
        state.config.publicUrl = data.publicUrl;
      }
    } catch {
      // Fall back to defaults cleanly.
    }
  }

  function setView(mode) {
    state.mode = mode;
    el.viewHome.hidden = mode !== "home";
    el.viewHost.hidden = mode !== "host";
    el.viewViewer.hidden = mode !== "viewer";
    el.topbarLivePill.hidden = mode !== "host";
    document.body.dataset.view = mode;
    if (mode === "viewer") {
      showViewerControls();
    } else {
      clearTimeout(state.controlsTimerId);
    }
  }

  function updateViewerCountText(count) {
    if (count === 0) {
      el.hostViewerCount.textContent = t("viewersZero");
    } else if (count === 1) {
      el.hostViewerCount.textContent = t("viewersOne");
    } else {
      el.hostViewerCount.textContent = t("viewersMany", { n: count });
    }
  }

  function updatePauseButtonUI() {
    el.pauseVideoLabel.textContent = state.videoPaused ? t("resumeVideo") : t("pauseVideo");
    el.hostPausedBadge.hidden = !state.videoPaused;
  }

  function updateHostAudioUI() {
    if (!state.localStream) {
      el.hostAudioBadge.hidden = true;
      el.hostMuteAudioBtn.hidden = true;
      return;
    }
    const audioTracks = state.localStream.getAudioTracks();
    el.hostAudioBadge.classList.remove("status-neutral", "status-ok", "status-warn");
    if (state.helperAudio && state.helperStatus !== "live") {
      const waiting = state.helperStatus === "connecting" || state.helperStatus === "pending";
      el.hostAudioBadge.hidden = false;
      el.hostAudioBadge.classList.add(waiting ? "status-neutral" : "status-warn");
      el.hostAudioBadge.textContent = t(HELPER_STATUS_KEYS[state.helperStatus] || "helperConnecting");
      el.hostMuteAudioBtn.hidden = true;
    } else if (audioTracks.length > 0) {
      el.hostAudioBadge.hidden = false;
      el.hostMuteAudioBtn.hidden = false;
      if (state.hostAudioMuted) {
        el.hostAudioBadge.classList.add("status-neutral");
        el.hostAudioBadge.textContent = t("audioMuted");
        el.hostMuteAudioLabel.textContent = t("unmuteAudio");
      } else {
        el.hostAudioBadge.classList.add("status-ok");
        el.hostAudioBadge.textContent = t(state.helperAudio ? "helperLive" : "audioActive");
        el.hostMuteAudioLabel.textContent = t("muteAudio");
      }
    } else if (el.audioModeSelect.value !== "off") {
      el.hostAudioBadge.hidden = false;
      el.hostAudioBadge.classList.add("status-warn");
      el.hostAudioBadge.textContent = t("audioNotCaptured");
      el.hostMuteAudioBtn.hidden = true;
    } else {
      el.hostAudioBadge.hidden = true;
      el.hostMuteAudioBtn.hidden = true;
    }
  }

  function toggleHostAudio() {
    if (!state.localStream) return;
    const audioTracks = state.localStream.getAudioTracks();
    if (audioTracks.length === 0) return;
    state.hostAudioMuted = !state.hostAudioMuted;
    audioTracks.forEach((tr) => {
      tr.enabled = !state.hostAudioMuted;
    });
    updateHostAudioUI();
  }

  function updateHostStreamMeta() {
    if (!state.localStream) {
      el.hostStreamMeta.textContent = "—";
      return;
    }
    const vTrack = state.localStream.getVideoTracks()[0];
    if (!vTrack) return;
    const s = vTrack.getSettings();
    const parts = [];
    if (s.width && s.height) parts.push(`${s.width}×${s.height}`);
    if (s.frameRate) parts.push(`${Math.round(s.frameRate)} fps`);
    if (state.localStream.getAudioTracks().length > 0) parts.push("Audio");
    if (state.hostNetText) parts.push(state.hostNetText);
    el.hostStreamMeta.textContent = parts.join(" · ") || "WebRTC";
  }

  function startHostTimer() {
    state.hostStartTs = Date.now();
    clearInterval(state.hostTimerId);
    const tick = () => {
      const elapsed = Math.max(0, Math.floor((Date.now() - state.hostStartTs) / 1000));
      const h = Math.floor(elapsed / 3600);
      const m = Math.floor((elapsed % 3600) / 60);
      const s = elapsed % 60;
      const pad = (n) => String(n).padStart(2, "0");
      el.hostTimer.textContent = h > 0 ? `${pad(h)}:${pad(m)}:${pad(s)}` : `${pad(m)}:${pad(s)}`;
    };
    tick();
    state.hostTimerId = setInterval(tick, 1000);
  }

  async function captureScreen() {
    if (!navigator.mediaDevices || typeof navigator.mediaDevices.getDisplayMedia !== "function") {
      throw new Error("UNSUPPORTED");
    }
    const preset = QUALITY_PRESETS[el.qualitySelect.value] || QUALITY_PRESETS["1080p30"];
    const audioMode = el.audioModeSelect.value || "isolated";
    const includeAudio = audioMode === "isolated" || audioMode === "system";
    const includeSystemAudio = audioMode === "system";
    const richConstraints = {
      video: {
        ...preset,
        cursor: "always"
      },
      audio: includeAudio
        ? {
            echoCancellation: false,
            noiseSuppression: false,
            autoGainControl: false,
            channelCount: 2,
            sampleRate: 48000
          }
        : false,
      windowAudio: includeAudio ? "window" : "exclude",
      systemAudio: includeSystemAudio ? "include" : "exclude",
      surfaceSwitching: "include",
      selfBrowserSurface: "exclude"
    };
    let stream;
    try {
      stream = await navigator.mediaDevices.getDisplayMedia(richConstraints);
    } catch (err) {
      // Fallback for browsers that reject extended displayMedia audio/windowAudio/systemAudio options.
      if (err && (err.name === "TypeError" || err.name === "OverconstrainedError")) {
        stream = await navigator.mediaDevices.getDisplayMedia({
          video: { ...preset },
          audio: includeAudio
        });
      } else {
        throw err;
      }
    }

    const video = stream.getVideoTracks()[0];
    if (video) {
      video.contentHint = el.contentSelect.value;
      // Browsers may ignore systemAudio; the whole screen always carries the calls.
      if (audioMode === "isolated" && video.getSettings().displaySurface === "monitor") {
        stream.getAudioTracks().forEach((tr) => {
          stream.removeTrack(tr);
          tr.stop();
        });
      }
    }
    stream.getAudioTracks().forEach((tr) => {
      tr.contentHint = "music";
    });
    if (state.helperAudio) stream.addTrack(state.helperAudio.track);
    return stream;
  }

  async function startHelperAudio(stream) {
    try {
      state.helperAudio = await window.QuickCastHelperAudio.start((status) => {
        state.helperStatus = status;
        updateHostAudioUI();
      });
      state.helperAudio.track.contentHint = "music";
      stream.addTrack(state.helperAudio.track);
    } catch {
      showToast(t("helperError"));
    }
  }

  function stopHelperAudio() {
    if (state.helperAudio) state.helperAudio.stop();
    state.helperAudio = null;
    state.helperStatus = "";
  }

  // Asks the browser which codecs this PC encodes in hardware, for the chosen quality.
  async function loadHostCodecs() {
    const caps = window.RTCRtpSender && RTCRtpSender.getCapabilities && RTCRtpSender.getCapabilities("video");
    if (!caps) return null;
    const preset = QUALITY_PRESETS[el.qualitySelect.value] || QUALITY_PRESETS["1080p30"];
    const codecs = await Promise.all(caps.codecs.map(async (codec) => {
      let hardware = false;
      try {
        const info = await navigator.mediaCapabilities.encodingInfo({
          type: "webrtc",
          video: {
            contentType: codec.sdpFmtpLine ? `${codec.mimeType};${codec.sdpFmtpLine}` : codec.mimeType,
            width: preset.width.ideal,
            height: preset.height.ideal,
            framerate: preset.frameRate.ideal,
            bitrate: rate.targetBitrate(el.qualitySelect.value, codec.mimeType)
          }
        });
        hardware = info.supported && info.powerEfficient;
      } catch {
        // Not a real codec (rtx, red...) or not supported by this browser.
      }
      return { codec, mimeType: codec.mimeType, sdpFmtpLine: codec.sdpFmtpLine, hardware };
    }));
    return rate.sortCodecs(codecs).map((c) => c.codec);
  }

  function uploadLimit() {
    return Number(el.uploadSelect.value) * 1_000_000;
  }

  // Applies each viewer's share of the upload. Runs on every join and leave, so
  // the others make room before the newcomer starts.
  function applyBitrates() {
    const quality = el.qualitySelect.value;
    const peers = Array.from(state.hostPeers, ([id, entry]) => ({
      id,
      target: rate.targetBitrate(quality, entry.net.codec),
      limit: entry.net.limit
    }));
    const caps = rate.allocate(peers, state.hostBudget);
    const preset = QUALITY_PRESETS[quality] || QUALITY_PRESETS["1080p30"];
    for (const [id, entry] of state.hostPeers) {
      for (const sender of entry.pc.getSenders()) {
        if (!sender.track) continue;
        const params = sender.getParameters();
        if (!params.encodings || params.encodings.length === 0) continue;
        const enc = params.encodings[0];
        if (sender.track.kind === "audio") {
          if (enc.maxBitrate === rate.AUDIO_BPS) continue;
          enc.maxBitrate = rate.AUDIO_BPS;
          enc.priority = "high";
        } else {
          const cap = caps.get(id);
          if (enc.maxBitrate && Math.abs(enc.maxBitrate - cap) < cap * 0.03) continue;
          enc.maxBitrate = cap;
          enc.maxFramerate = preset.frameRate.max;
          params.degradationPreference =
            el.contentSelect.value === "detail" ? "maintain-resolution" : "balanced";
        }
        sender.setParameters(params).catch(() => {});
      }
    }
    return caps;
  }

  async function samplePeer(entry) {
    const stats = await entry.pc.getStats();
    const net = entry.net;
    const sample = { loss: 0, rtt: 0, baseRtt: 0, sentBps: 0 };
    let available = 0;
    let limited = false;
    stats.forEach((report) => {
      if (report.type === "outbound-rtp") {
        const prev = net.sent.get(report.id);
        if (prev && report.timestamp > prev.timestamp) {
          sample.sentBps += ((report.bytesSent - prev.bytes) * 8000) / (report.timestamp - prev.timestamp);
        }
        net.sent.set(report.id, { bytes: report.bytesSent, timestamp: report.timestamp });
        if (report.kind === "video") {
          limited = report.qualityLimitationReason === "bandwidth";
          const codec = stats.get(report.codecId);
          if (codec) net.codec = codec.mimeType;
        }
      } else if (report.type === "remote-inbound-rtp" && report.kind === "video") {
        sample.loss = report.fractionLost || 0;
      } else if (report.type === "candidate-pair" && report.nominated && report.state === "succeeded") {
        sample.rtt = report.currentRoundTripTime || 0;
        available = report.availableOutgoingBitrate || 0;
      }
    });
    if (sample.rtt > 0) net.baseRtt = Math.min(net.baseRtt || sample.rtt, sample.rtt);
    sample.baseRtt = net.baseRtt;
    // Room to grow: the estimate rises again when this viewer's link improves.
    net.limit = limited && available ? Math.max(available * 1.5, 1_000_000) : 0;
    return sample;
  }

  async function updateRates() {
    const entries = Array.from(state.hostPeers.values()).filter((e) => e.pc.connectionState === "connected");
    const samples = (await Promise.all(entries.map((e) => samplePeer(e).catch(() => null)))).filter(Boolean);
    if (state.mode !== "host") return;
    const sentBps = samples.reduce((sum, s) => sum + s.sentBps, 0);
    const wantedBps = entries.reduce(
      (sum, e) => sum + rate.targetBitrate(el.qualitySelect.value, e.net.codec) + rate.AUDIO_BPS, 0);
    state.hostBudget = rate.nextBudget(state.hostBudget, {
      congested: rate.isCongested(samples), sentBps, wantedBps, limit: uploadLimit()
    });
    applyBitrates();

    const codecs = new Set(entries.map((e) => e.net.codec.replace("video/", "")).filter(Boolean));
    state.hostNetText = entries.length > 0
      ? [`↑ ${(sentBps / 1e6).toFixed(1)} Mbps`, ...codecs].join(" · ")
      : "";
    updateHostStreamMeta();
  }

  async function startHosting() {
    el.startShareBtn.disabled = true;
    try {
      const stream = await captureScreen();
      if (el.audioModeSelect.value === "helper") await startHelperAudio(stream);
      state.hostCodecs = await loadHostCodecs().catch(() => null);
      const res = await fetch("/api/rooms", { method: "POST" }).catch((err) => {
        stream.getTracks().forEach((tr) => tr.stop());
        throw err;
      });
      if (!res.ok) {
        stopHelperAudio();
        stream.getTracks().forEach((tr) => tr.stop());
        const errBody = await res.json().catch(() => ({}));
        showToast(errBody.error || t("errConnTitle"));
        return;
      }
      const room = await res.json();

      state.localStream = stream;
      state.roomCode = room.code;
      state.hostToken = room.hostToken;
      state.shortUrl = room.shortUrl || `${window.location.origin}/${room.code}`;
      state.videoPaused = false;
      state.hostAudioMuted = false;

      bindLocalStreamEvents(stream);

      el.localPreview.srcObject = stream;
      el.hostCodeDisplay.textContent = room.formattedCode || formatCode(room.code);
      el.topbarCode.textContent = el.hostCodeDisplay.textContent;
      el.hostShortLink.value = state.shortUrl;
      updateViewerCountText(0);
      updatePauseButtonUI();
      updateHostAudioUI();
      updateHostStreamMeta();
      startHostTimer();
      state.hostBudget = uploadLimit() || rate.START_BUDGET_BPS;
      clearInterval(state.hostRateTimerId);
      state.hostRateTimerId = setInterval(() => updateRates().catch(() => {}), RATE_INTERVAL_MS);
      setView("host");

      connectHostSignaling();
    } catch (err) {
      stopHelperAudio();
      if (err && err.message === "UNSUPPORTED") {
        showToast(t("errUnsupported"));
      } else {
        showToast(t("errScreenDenied"));
      }
    } finally {
      el.startShareBtn.disabled = false;
    }
  }

  function bindLocalStreamEvents(stream) {
    const videoTrack = stream.getVideoTracks()[0];
    if (videoTrack) {
      videoTrack.onended = () => {
        if (state.mode === "host" && state.localStream === stream) {
          stopHosting(true);
        }
      };
    }
  }

  function connectHostSignaling() {
    const ws = new WebSocket(wsURL());
    state.ws = ws;

    ws.onopen = () => {
      ws.send(JSON.stringify({
        type: "auth",
        role: "host",
        code: state.roomCode,
        hostToken: state.hostToken
      }));
    };

    ws.onmessage = async (event) => {
      let msg;
      try {
        msg = JSON.parse(event.data);
      } catch {
        return;
      }

      switch (msg.type) {
        case "ready":
          updateViewerCountText(msg.viewerCount || 0);
          break;
        case "viewer_joined":
          updateViewerCountText(msg.viewerCount || state.hostPeers.size + 1);
          await createOfferForViewer(msg.peerId);
          break;
        case "viewer_left":
          closeHostPeer(msg.peerId);
          updateViewerCountText(typeof msg.viewerCount === "number" ? msg.viewerCount : state.hostPeers.size);
          break;
        case "answer":
          await handleHostAnswer(msg.from, msg.sdp);
          break;
        case "ice":
          await handleHostICE(msg.from, msg.candidate);
          break;
        case "error":
          showToast(msg.message || t("errConnTitle"));
          stopHosting(false);
          break;
      }
    };

    ws.onclose = () => {
      if (state.mode === "host") {
        stopHosting(false);
      }
    };
  }

  async function createOfferForViewer(peerId) {
    if (!state.localStream || !peerId) return;
    closeHostPeer(peerId);

    const pc = new RTCPeerConnection({ iceServers: state.config.iceServers });
    const entry = {
      pc,
      pendingCandidates: [],
      remoteDescSet: false,
      net: { codec: "", limit: 0, baseRtt: 0, sent: new Map() }
    };
    state.hostPeers.set(peerId, entry);

    state.localStream.getTracks().forEach((track) => {
      const transceiver = pc.addTransceiver(track, { direction: "sendonly", streams: [state.localStream] });
      if (track.kind === "video" && state.hostCodecs) {
        try {
          transceiver.setCodecPreferences(state.hostCodecs);
        } catch {
          // Keep the browser's own order.
        }
      }
    });

    pc.onicecandidate = (e) => {
      if (e.candidate && state.ws && state.ws.readyState === WebSocket.OPEN) {
        state.ws.send(JSON.stringify({
          type: "ice",
          target: peerId,
          candidate: e.candidate
        }));
      }
    };

    pc.onconnectionstatechange = () => {
      if (pc.connectionState === "failed" || pc.connectionState === "closed") {
        closeHostPeer(peerId);
      }
    };

    try {
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);
      if (state.ws && state.ws.readyState === WebSocket.OPEN) {
        state.ws.send(JSON.stringify({
          type: "offer",
          target: peerId,
          sdp: pc.localDescription
        }));
      }
    } catch {
      closeHostPeer(peerId);
    }
  }

  async function handleHostAnswer(peerId, sdp) {
    const entry = state.hostPeers.get(peerId);
    if (!entry || !sdp) return;
    try {
      const share = applyBitrates().get(peerId) || 0;
      const tuned = rate.withStartBitrate(rate.withStereoOpus(sdp.sdp), Math.min(share * 0.6, 3_000_000));
      await entry.pc.setRemoteDescription({ type: sdp.type, sdp: tuned });
      entry.remoteDescSet = true;
      applyBitrates();
      for (const candidate of entry.pendingCandidates) {
        await entry.pc.addIceCandidate(new RTCIceCandidate(candidate)).catch(() => {});
      }
      entry.pendingCandidates = [];
    } catch {
      closeHostPeer(peerId);
    }
  }

  async function handleHostICE(peerId, candidate) {
    const entry = state.hostPeers.get(peerId);
    if (!entry || !candidate) return;
    if (!entry.remoteDescSet) {
      entry.pendingCandidates.push(candidate);
      return;
    }
    try {
      await entry.pc.addIceCandidate(new RTCIceCandidate(candidate));
    } catch {
      // Ignore late or duplicate candidates.
    }
  }

  function closeHostPeer(peerId) {
    const entry = state.hostPeers.get(peerId);
    if (!entry) return;
    entry.pc.onicecandidate = null;
    entry.pc.onconnectionstatechange = null;
    entry.pc.close();
    state.hostPeers.delete(peerId);
    applyBitrates();
  }

  async function switchSharedScreen() {
    if (state.mode !== "host") return;
    try {
      const newStream = await captureScreen();
      const oldStream = state.localStream;
      const newVideo = newStream.getVideoTracks()[0];
      const newAudio = newStream.getAudioTracks()[0] || null;

      if (newVideo && state.videoPaused) {
        newVideo.enabled = false;
      }
      if (newAudio && state.hostAudioMuted) {
        newAudio.enabled = false;
      }

      for (const [peerId, entry] of state.hostPeers) {
        const senders = entry.pc.getSenders();
        let needsRenegotiation = false;

        const videoSender = senders.find((s) => s.track && s.track.kind === "video");
        if (videoSender && newVideo) {
          await videoSender.replaceTrack(newVideo);
        } else if (!videoSender && newVideo) {
          entry.pc.addTrack(newVideo, newStream);
          needsRenegotiation = true;
        }

        const audioSender = senders.find((s) => s.track && s.track.kind === "audio") ||
          entry.pc.getTransceivers().map((tr) => tr.sender).find((s) => {
            const tr = entry.pc.getTransceivers().find((x) => x.sender === s);
            return tr && tr.receiver && tr.receiver.track && tr.receiver.track.kind === "audio";
          });

        if (audioSender) {
          await audioSender.replaceTrack(newAudio);
        } else if (newAudio) {
          entry.pc.addTrack(newAudio, newStream);
          needsRenegotiation = true;
        }

        if (needsRenegotiation && state.ws && state.ws.readyState === WebSocket.OPEN) {
          try {
            const offer = await entry.pc.createOffer();
            await entry.pc.setLocalDescription(offer);
            state.ws.send(JSON.stringify({
              type: "offer",
              target: peerId,
              sdp: entry.pc.localDescription
            }));
          } catch {
            // Keep existing session if renegotiation fails.
          }
        }
      }

      state.localStream = newStream;
      bindLocalStreamEvents(newStream);
      el.localPreview.srcObject = newStream;
      updateHostAudioUI();
      updateHostStreamMeta();

      if (oldStream) {
        oldStream.getTracks().forEach((tr) => {
          if (state.helperAudio && tr === state.helperAudio.track) return;
          tr.onended = null;
          tr.stop();
        });
      }
      showToast(t("screenSwitched"));
    } catch {
      // User cancelled picker; keep current screen active.
    }
  }

  function togglePauseVideo() {
    if (!state.localStream) return;
    state.videoPaused = !state.videoPaused;
    state.localStream.getVideoTracks().forEach((tr) => {
      tr.enabled = !state.videoPaused;
    });
    updatePauseButtonUI();
  }

  function stopHosting(sendEndSignal) {
    clearInterval(state.hostTimerId);
    state.hostTimerId = null;
    clearInterval(state.hostRateTimerId);
    state.hostRateTimerId = null;
    state.hostNetText = "";

    if (state.ws) {
      const ws = state.ws;
      state.ws = null;
      if (sendEndSignal && ws.readyState === WebSocket.OPEN) {
        try {
          ws.send(JSON.stringify({ type: "end" }));
        } catch {}
      }
      ws.onclose = null;
      ws.close();
    }

    for (const peerId of Array.from(state.hostPeers.keys())) {
      closeHostPeer(peerId);
    }

    if (state.localStream) {
      state.localStream.getTracks().forEach((tr) => {
        tr.onended = null;
        tr.stop();
      });
      state.localStream = null;
    }
    stopHelperAudio();

    el.localPreview.srcObject = null;
    state.roomCode = "";
    state.hostToken = "";
    state.shortUrl = "";
    state.videoPaused = false;
    state.hostAudioMuted = false;
    updateHostAudioUI();
    setView("home");
  }

  /* VIEWER FLOW */
  function startViewing(code, pushHistory = true) {
    const clean = extractCode(code);
    if (clean.length !== 9) {
      el.codeError.textContent = t("invalidCode");
      el.codeError.hidden = false;
      return;
    }

    el.codeError.hidden = true;
    cleanupViewerConnection();
    state.roomCode = clean;
    state.viewerEnded = false;

    if (pushHistory && window.location.pathname !== `/${clean}`) {
      window.history.pushState({ code: clean }, "", `/${clean}`);
    }

    el.viewerCodeBadge.textContent = formatCode(clean);
    el.viewerStats.hidden = true;
    el.viewerVolumeGroup.hidden = true;
    el.unmutePrompt.hidden = true;
    el.viewerPipBtn.hidden = !document.pictureInPictureEnabled;
    setViewerStatus("connecting");
    showViewerOverlay("loading", t("connectingTitle"), t("connectingDesc"));
    setView("viewer");

    connectViewerSignaling(clean);
  }

  function setViewerStatus(kind) {
    el.viewerStatusPill.classList.remove("status-live", "status-neutral");
    if (kind === "live") {
      el.viewerStatusPill.classList.add("status-live");
      el.viewerLiveDot.hidden = false;
      el.viewerStatusText.textContent = t("connectedLive");
    } else if (kind === "ended") {
      el.viewerStatusPill.classList.add("status-neutral");
      el.viewerLiveDot.hidden = true;
      el.viewerStatusText.textContent = t("ended");
    } else {
      el.viewerStatusPill.classList.add("status-neutral");
      el.viewerLiveDot.hidden = true;
      el.viewerStatusText.textContent = t("connecting");
    }
  }

  function showViewerOverlay(kind, title, desc, showRetry = false) {
    el.viewerOverlay.hidden = false;
    el.viewerSpinner.hidden = kind !== "loading";
    el.viewerOverlayIcon.hidden = kind === "loading";
    el.viewerOverlayTitle.textContent = title;
    el.viewerOverlayDesc.textContent = desc;
    el.viewerOverlayActions.hidden = kind === "loading";
    el.viewerRetryBtn.hidden = !showRetry;
  }

  function hideViewerOverlay() {
    el.viewerOverlay.hidden = true;
  }

  function connectViewerSignaling(code) {
    const ws = new WebSocket(wsURL());
    state.ws = ws;

    ws.onopen = () => {
      ws.send(JSON.stringify({
        type: "auth",
        role: "viewer",
        code
      }));
    };

    ws.onmessage = async (event) => {
      let msg;
      try {
        msg = JSON.parse(event.data);
      } catch {
        return;
      }

      switch (msg.type) {
        case "ready":
          break;
        case "offer":
          await handleViewerOffer(msg.sdp);
          break;
        case "ice":
          await handleViewerICE(msg.candidate);
          break;
        case "stream_ended":
          state.viewerEnded = true;
          cleanupViewerConnection();
          setViewerStatus("ended");
          showViewerOverlay("ended", t("errEndedTitle"), t("errEndedDesc"), false);
          break;
        case "error":
          state.viewerEnded = true;
          cleanupViewerConnection();
          setViewerStatus("ended");
          if (msg.errorCode === "room_not_found" || msg.errorCode === "host_not_ready") {
            showViewerOverlay("error", t("errNotFoundTitle"), t("errNotFoundDesc"), true);
          } else if (msg.errorCode === "room_full") {
            showViewerOverlay("error", t("errFullTitle"), t("errFullDesc"), true);
          } else {
            showViewerOverlay("error", t("errConnTitle"), msg.message || t("errConnDesc"), true);
          }
          break;
      }
    };

    ws.onclose = () => {
      if (state.mode === "viewer" && !state.viewerEnded) {
        cleanupViewerConnection();
        setViewerStatus("ended");
        showViewerOverlay("error", t("errConnTitle"), t("errConnDesc"), true);
      }
    };
  }

  async function handleViewerOffer(sdp) {
    if (!sdp) return;

    let pc = state.viewerPC;
    if (!pc || pc.signalingState === "closed" || pc.connectionState === "failed") {
      closeViewerPC();
      pc = new RTCPeerConnection({ iceServers: state.config.iceServers });
      state.viewerPC = pc;
      state.viewerRemoteStream = new MediaStream();
      state.viewerUserMuted = false;
      state.viewerPendingCandidates = [];
      state.viewerRemoteDescSet = false;

      pc.onicecandidate = (e) => {
        if (e.candidate && state.ws && state.ws.readyState === WebSocket.OPEN) {
          state.ws.send(JSON.stringify({
            type: "ice",
            candidate: e.candidate
          }));
        }
      };

      pc.ontrack = (event) => {
        const remoteStream = state.viewerRemoteStream || new MediaStream();
        state.viewerRemoteStream = remoteStream;

        const track = event.track;
        if (track && !remoteStream.getTracks().some((tr) => tr.id === track.id)) {
          remoteStream.addTrack(track);
        }
        if (event.streams && event.streams[0]) {
          event.streams[0].getTracks().forEach((tr) => {
            if (!remoteStream.getTracks().some((existing) => existing.id === tr.id)) {
              remoteStream.addTrack(tr);
            }
          });
        }

        if (el.remoteVideo.srcObject !== remoteStream) {
          el.remoteVideo.srcObject = remoteStream;
        }
        el.remoteVideo.volume = state.viewerVolume;

        const hasAudio = remoteStream.getAudioTracks().length > 0;
        if (hasAudio) {
          el.viewerVolumeGroup.hidden = false;
        }
        attemptRemotePlayback(remoteStream);
      };

      pc.onconnectionstatechange = () => {
        if (pc.connectionState === "connected") {
          setViewerStatus("live");
          hideViewerOverlay();
          showViewerControls();
          startViewerStats();
        } else if (pc.connectionState === "failed" || pc.connectionState === "disconnected") {
          if (!state.viewerEnded && state.mode === "viewer") {
            setViewerStatus("connecting");
          }
        }
      };
    }

    try {
      await pc.setRemoteDescription(new RTCSessionDescription(sdp));
      state.viewerRemoteDescSet = true;
      for (const candidate of state.viewerPendingCandidates) {
        await pc.addIceCandidate(new RTCIceCandidate(candidate)).catch(() => {});
      }
      state.viewerPendingCandidates = [];

      const answer = await pc.createAnswer();
      await pc.setLocalDescription({ type: answer.type, sdp: rate.withStereoOpus(answer.sdp) });
      if (state.ws && state.ws.readyState === WebSocket.OPEN) {
        state.ws.send(JSON.stringify({
          type: "answer",
          sdp: pc.localDescription
        }));
      }
    } catch {
      showViewerOverlay("error", t("errConnTitle"), t("errConnDesc"), true);
    }
  }

  async function handleViewerICE(candidate) {
    if (!state.viewerPC || !candidate) return;
    if (!state.viewerRemoteDescSet) {
      state.viewerPendingCandidates.push(candidate);
      return;
    }
    try {
      await state.viewerPC.addIceCandidate(new RTCIceCandidate(candidate));
    } catch {
      // Ignore late candidates.
    }
  }

  async function attemptRemotePlayback(stream) {
    const hasAudio = stream && stream.getAudioTracks().length > 0;
    if (state.viewerUserMuted) {
      el.remoteVideo.muted = true;
      await el.remoteVideo.play().catch(() => {});
      el.unmutePrompt.hidden = true;
      updateMuteButtonUI();
      return;
    }

    el.remoteVideo.muted = false;
    el.remoteVideo.volume = state.viewerVolume;
    try {
      await el.remoteVideo.play();
      el.unmutePrompt.hidden = true;
    } catch {
      // Browser autoplay policy blocked unmuted playback; play muted and prompt to unmute.
      el.remoteVideo.muted = true;
      await el.remoteVideo.play().catch(() => {});
      if (hasAudio) {
        el.unmutePrompt.hidden = false;
      }
    }
    updateMuteButtonUI();
  }

  function updateMuteButtonUI() {
    const muted = el.remoteVideo.muted;
    const onIcon = el.viewerMuteBtn.querySelector(".icon-vol-on");
    const offIcon = el.viewerMuteBtn.querySelector(".icon-vol-off");
    if (onIcon && offIcon) {
      onIcon.hidden = muted;
      offIcon.hidden = !muted;
    }
    el.viewerMuteLabel.textContent = muted ? t("unmute") : t("mute");
    const level = muted ? 0 : state.viewerVolume;
    el.viewerVolume.value = String(level);
    el.viewerVolume.style.setProperty("--fill", `${Math.round(level * 100)}%`);
    syncControlTitles();
  }

  function updateFitButtonUI() {
    const filled = el.viewerStage.classList.contains("fill-mode");
    el.viewerFitLabel.textContent = filled ? t("fitContain") : t("fitFill");
    syncControlTitles();
  }

  function updateFullscreenUI() {
    const full = Boolean(document.fullscreenElement);
    el.viewerFullscreenLabel.textContent = full ? t("exitFullscreen") : t("fullscreen");
    el.viewerFullscreenBtn.querySelector(".icon-fs-enter").hidden = full;
    el.viewerFullscreenBtn.querySelector(".icon-fs-exit").hidden = !full;
    syncControlTitles();
  }

  // Icon-only controls show their hidden label as a tooltip.
  function syncControlTitles() {
    el.viewerControls.querySelectorAll(".ctrl-btn").forEach((btn) => {
      const label = btn.querySelector(".sr-only, .ctrl-label");
      if (label) btn.title = label.textContent;
    });
  }

  function setViewerVolume(level) {
    const v = Math.min(1, Math.max(0, Math.round(level * 100) / 100));
    if (v > 0) {
      state.viewerVolume = v;
      localStorage.setItem("qc_volume", String(v));
      el.remoteVideo.volume = v;
    }
    const muted = v === 0;
    if (el.remoteVideo.muted !== muted) {
      el.remoteVideo.muted = muted;
      state.viewerUserMuted = muted;
      if (!muted) el.remoteVideo.play().catch(() => {});
    }
    el.unmutePrompt.hidden = true;
    updateMuteButtonUI();
  }

  function toggleViewerMute() {
    el.remoteVideo.muted = !el.remoteVideo.muted;
    state.viewerUserMuted = el.remoteVideo.muted;
    if (!el.remoteVideo.muted) {
      el.remoteVideo.volume = state.viewerVolume;
      el.remoteVideo.play().catch(() => {});
    }
    el.unmutePrompt.hidden = true;
    updateMuteButtonUI();
  }

  async function toggleViewerFullscreen() {
    try {
      if (document.fullscreenElement) {
        await document.exitFullscreen();
      } else {
        await el.viewerStage.requestFullscreen();
      }
    } catch {
      // Ignore fullscreen errors.
    }
  }

  // Controls fade out while the stream plays untouched, like a video player.
  function showViewerControls() {
    el.viewerStage.classList.remove("controls-hidden");
    clearTimeout(state.controlsTimerId);
    state.controlsTimerId = setTimeout(() => {
      const busy = !el.viewerOverlay.hidden ||
        el.viewerControls.matches(":hover") ||
        el.viewerControls.contains(document.activeElement);
      if (state.mode === "viewer" && !busy) {
        el.viewerStage.classList.add("controls-hidden");
      } else if (state.mode === "viewer") {
        showViewerControls();
      }
    }, 2800);
  }

  function handleViewerKeys(e) {
    if (state.mode !== "viewer" || e.ctrlKey || e.metaKey || e.altKey) return;
    if (e.target instanceof HTMLElement && e.target.matches("input:not([type=range]), textarea, select")) return;
    const key = e.key.toLowerCase();
    if (key === "f") {
      toggleViewerFullscreen();
    } else if (key === "m") {
      if (!el.viewerVolumeGroup.hidden) toggleViewerMute();
    } else if (e.key === "ArrowUp" || e.key === "ArrowDown") {
      if (el.viewerVolumeGroup.hidden || e.target === el.viewerVolume) return;
      const current = el.remoteVideo.muted ? 0 : state.viewerVolume;
      setViewerVolume(current + (e.key === "ArrowUp" ? 0.1 : -0.1));
    } else {
      return;
    }
    e.preventDefault();
    showViewerControls();
  }

  function startViewerStats() {
    clearInterval(state.viewerStatsTimerId);
    state.viewerStatsTimerId = setInterval(async () => {
      if (!state.viewerPC) return;
      try {
        const stats = await state.viewerPC.getStats();
        let width = 0;
        let height = 0;
        let fps = 0;
        let rttMs = null;
        stats.forEach((report) => {
          if (report.type === "inbound-rtp" && report.kind === "video") {
            if (report.frameWidth) width = report.frameWidth;
            if (report.frameHeight) height = report.frameHeight;
            if (report.framesPerSecond) fps = Math.round(report.framesPerSecond);
          }
          if (report.type === "candidate-pair" && report.state === "succeeded" && typeof report.currentRoundTripTime === "number") {
            rttMs = Math.round(report.currentRoundTripTime * 1000);
          }
        });
        const parts = [];
        if (width && height) parts.push(`${width}×${height}`);
        if (fps) parts.push(`${fps} fps`);
        if (rttMs !== null) parts.push(`${rttMs} ms`);
        if (parts.length > 0) {
          el.viewerStats.textContent = parts.join(" · ");
          el.viewerStats.hidden = false;
        }
      } catch {
        // Ignore stats errors.
      }
    }, 2000);
  }

  function closeViewerPC() {
    clearInterval(state.viewerStatsTimerId);
    state.viewerStatsTimerId = null;
    if (state.viewerPC) {
      state.viewerPC.onicecandidate = null;
      state.viewerPC.ontrack = null;
      state.viewerPC.onconnectionstatechange = null;
      state.viewerPC.close();
      state.viewerPC = null;
    }
    state.viewerRemoteStream = null;
    state.viewerUserMuted = false;
    state.viewerPendingCandidates = [];
    state.viewerRemoteDescSet = false;
  }

  function cleanupViewerConnection() {
    if (state.ws) {
      const ws = state.ws;
      state.ws = null;
      ws.onclose = null;
      ws.close();
    }
    closeViewerPC();
    el.remoteVideo.srcObject = null;
    el.unmutePrompt.hidden = true;
    el.viewerStats.hidden = true;
  }

  function leaveViewer() {
    state.viewerEnded = true;
    cleanupViewerConnection();
    state.roomCode = "";
    if (document.fullscreenElement) {
      document.exitFullscreen().catch(() => {});
    }
    if (window.location.pathname !== "/") {
      window.history.pushState({}, "", "/");
    }
    setView("home");
  }

  async function copyText(text, toastKey) {
    try {
      await navigator.clipboard.writeText(text);
      showToast(t(toastKey));
    } catch {
      const temp = document.createElement("textarea");
      temp.value = text;
      temp.style.position = "fixed";
      temp.style.opacity = "0";
      document.body.appendChild(temp);
      temp.select();
      document.execCommand("copy");
      temp.remove();
      showToast(t(toastKey));
    }
  }

  function updateAudioHint() {
    const helper = el.audioModeSelect.value === "helper";
    el.audioModeHint.hidden = helper;
    el.helperHint.hidden = !helper;
  }

  const SHARE_PREF_SELECTS = ["qualitySelect", "contentSelect", "audioModeSelect", "uploadSelect"];
  const AUDIO_SHORT_KEYS = {
    isolated: "audioShortIsolated",
    helper: "audioShortHelper",
    system: "audioShortSystem",
    off: "audioShortOff"
  };

  function loadSharePrefs() {
    let prefs = {};
    try {
      prefs = JSON.parse(localStorage.getItem("qc_share_prefs") || "{}") || {};
    } catch {
      prefs = {};
    }
    for (const id of SHARE_PREF_SELECTS) {
      const select = el[id];
      const saved = prefs[id];
      if (typeof saved === "string" && Array.from(select.options).some((o) => o.value === saved)) {
        select.value = saved;
      }
    }
    const volume = Number(localStorage.getItem("qc_volume"));
    if (volume > 0 && volume <= 1) state.viewerVolume = volume;
  }

  function saveSharePrefs() {
    const prefs = {};
    for (const id of SHARE_PREF_SELECTS) prefs[id] = el[id].value;
    localStorage.setItem("qc_share_prefs", JSON.stringify(prefs));
  }

  // One line under "Stream options" so the choices stay visible when collapsed.
  function updateShareSummary() {
    const quality = el.qualitySelect.selectedOptions[0];
    const match = quality && quality.textContent.match(/\(([^)]+)\)/);
    const parts = [match ? match[1] : el.qualitySelect.value];
    parts.push(t(el.contentSelect.value === "detail" ? "contentShortDetail" : "contentShortMotion"));
    parts.push(t(AUDIO_SHORT_KEYS[el.audioModeSelect.value] || "audioShortIsolated"));
    const upload = Number(el.uploadSelect.value);
    if (upload > 0) parts.push(t("uploadShort", { n: upload }));
    el.shareSummary.textContent = parts.join(" · ");
  }

  function bindEvents() {
    el.themeToggle.addEventListener("click", toggleTheme);
    el.langToggle.addEventListener("click", toggleLang);

    el.brandLink.addEventListener("click", (e) => {
      e.preventDefault();
      if (state.mode === "host") {
        stopHosting(true);
      } else if (state.mode === "viewer") {
        leaveViewer();
      }
    });

    el.startShareBtn.addEventListener("click", startHosting);
    el.audioModeSelect.addEventListener("change", updateAudioHint);
    SHARE_PREF_SELECTS.forEach((id) => {
      el[id].addEventListener("change", () => {
        saveSharePrefs();
        updateShareSummary();
      });
    });
    el.hostMuteAudioBtn.addEventListener("click", toggleHostAudio);
    el.switchScreenBtn.addEventListener("click", switchSharedScreen);
    el.pauseVideoBtn.addEventListener("click", togglePauseVideo);
    el.stopShareBtn.addEventListener("click", () => stopHosting(true));

    el.copyCodeBtn.addEventListener("click", () => {
      if (state.roomCode) copyText(state.roomCode, "copiedCode");
    });

    el.copyLinkBtn.addEventListener("click", () => {
      if (state.shortUrl) copyText(state.shortUrl, "copiedLink");
    });

    el.codeInput.addEventListener("input", () => {
      const digits = extractCode(el.codeInput.value);
      el.codeInput.value = formatCode(digits);
      el.codeError.hidden = true;
    });

    el.joinForm.addEventListener("submit", (e) => {
      e.preventDefault();
      startViewing(el.codeInput.value, true);
    });

    el.viewerMuteBtn.addEventListener("click", toggleViewerMute);
    el.viewerVolume.addEventListener("input", () => setViewerVolume(Number(el.viewerVolume.value)));

    el.unmutePrompt.addEventListener("click", () => {
      state.viewerUserMuted = false;
      el.remoteVideo.muted = false;
      el.remoteVideo.volume = state.viewerVolume;
      el.remoteVideo.play().catch(() => {});
      el.unmutePrompt.hidden = true;
      updateMuteButtonUI();
    });

    el.viewerFitBtn.addEventListener("click", () => {
      el.viewerStage.classList.toggle("fill-mode");
      updateFitButtonUI();
    });

    el.viewerPipBtn.addEventListener("click", async () => {
      try {
        if (document.pictureInPictureElement) {
          await document.exitPictureInPicture();
        } else if (el.remoteVideo.requestPictureInPicture) {
          await el.remoteVideo.requestPictureInPicture();
        }
      } catch {
        // Ignore PiP failures.
      }
    });

    el.viewerFullscreenBtn.addEventListener("click", toggleViewerFullscreen);
    document.addEventListener("fullscreenchange", updateFullscreenUI);
    document.addEventListener("keydown", handleViewerKeys);
    ["pointermove", "pointerdown", "focusin"].forEach((type) => {
      el.viewerStage.addEventListener(type, showViewerControls);
    });
    el.remoteVideo.addEventListener("dblclick", toggleViewerFullscreen);

    el.viewerLeaveBtn.addEventListener("click", leaveViewer);
    el.viewerHomeBtn.addEventListener("click", leaveViewer);
    el.viewerRetryBtn.addEventListener("click", () => {
      if (state.roomCode) startViewing(state.roomCode, false);
    });

    window.addEventListener("popstate", () => {
      const code = extractCode(window.location.pathname);
      if (code.length === 9) {
        startViewing(code, false);
      } else {
        if (state.mode === "viewer") leaveViewer();
      }
    });

    window.addEventListener("beforeunload", () => {
      if (state.mode === "host" && state.ws && state.ws.readyState === WebSocket.OPEN) {
        try {
          state.ws.send(JSON.stringify({ type: "end" }));
        } catch {}
      }
    });
  }

  async function init() {
    initTheme();
    loadSharePrefs();
    initLang();
    bindEvents();
    updateAudioHint(); // The browser may restore the previous choice on reload.
    updateShareSummary();

    if (!window.isSecureContext) {
      el.insecureBanner.hidden = false;
    }

    await loadConfig();

    const pathCode = extractCode(window.location.pathname);
    if (pathCode.length === 9) {
      startViewing(pathCode, false);
    } else {
      setView("home");
    }
  }

  init();
})();
