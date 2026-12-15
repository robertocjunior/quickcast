(() => {
  "use strict";

  const I18N = {
    "pt-BR": {
      pageTitle: "QuickCast — Compartilhamento de tela",
      live: "AO VIVO",
      insecureContextWarning: "A captura de tela exige HTTPS (ou localhost). Acesse usando seu domínio seguro.",
      heroTitle: "Compartilhe sua tela em segundos",
      heroSubtitle: "Transmissão direta ponto a ponto via WebRTC com link curto exclusivo de 9 dígitos. Sem instalações ou contas.",
      shareCardTitle: "Transmitir tela",
      shareCardDesc: "Gere um código de 9 dígitos e um link encurtado para compartilhar sua tela ou janela.",
      qualityLabel: "Qualidade da transmissão",
      qualityBalanced: "Full HD (1080p · 30 fps) — Recomendado",
      qualitySmooth: "Alta fluidez (1080p · 60 fps)",
      qualityLite: "Economia de banda (720p · 30 fps)",
      audioModeLabel: "Áudio da transmissão",
      audioModeIsolated: "Somente janela ou aba (ignora Discord/calls)",
      audioModeSystem: "Áudio completo do sistema (tela inteira)",
      audioModeOff: "Sem áudio",
      audioModeHint: "Ao compartilhar uma Janela ou Aba, apenas o som dela é enviado (o Discord fica de fora).",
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
      heroTitle: "Share your screen in seconds",
      heroSubtitle: "Direct peer-to-peer WebRTC screen sharing with a unique 9-digit short link. No installs or accounts.",
      shareCardTitle: "Share screen",
      shareCardDesc: "Generate a 9-digit code and shortened link to broadcast your screen or window.",
      qualityLabel: "Stream quality",
      qualityBalanced: "Full HD (1080p · 30 fps) — Recommended",
      qualitySmooth: "High smoothness (1080p · 60 fps)",
      qualityLite: "Low bandwidth (720p · 30 fps)",
      audioModeLabel: "Stream audio",
      audioModeIsolated: "Window or tab only (excludes Discord/calls)",
      audioModeSystem: "Full system audio (entire screen)",
      audioModeOff: "No audio",
      audioModeHint: "When sharing a Window or Tab, only its audio is sent (Discord stays excluded).",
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
    hostPeers: new Map(), // peerId -> { pc, pendingCandidates, remoteDescSet }
    hostStartTs: 0,
    hostTimerId: null,
    viewerPC: null,
    viewerRemoteStream: null,
    viewerUserMuted: false,
    viewerPendingCandidates: [],
    viewerRemoteDescSet: false,
    viewerStatsTimerId: null,
    viewerEnded: false,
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
    audioModeSelect: document.getElementById("audioModeSelect"),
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
    viewerMuteBtn: document.getElementById("viewerMuteBtn"),
    viewerMuteLabel: document.getElementById("viewerMuteLabel"),
    viewerFitBtn: document.getElementById("viewerFitBtn"),
    viewerFitLabel: document.getElementById("viewerFitLabel"),
    viewerPipBtn: document.getElementById("viewerPipBtn"),
    viewerFullscreenBtn: document.getElementById("viewerFullscreenBtn"),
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
    if (audioTracks.length > 0) {
      el.hostAudioBadge.hidden = false;
      el.hostMuteAudioBtn.hidden = false;
      if (state.hostAudioMuted) {
        el.hostAudioBadge.classList.add("status-neutral");
        el.hostAudioBadge.textContent = t("audioMuted");
        el.hostMuteAudioLabel.textContent = t("unmuteAudio");
      } else {
        el.hostAudioBadge.classList.add("status-ok");
        el.hostAudioBadge.textContent = t("audioActive");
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
    const includeAudio = audioMode !== "off";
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
    try {
      return await navigator.mediaDevices.getDisplayMedia(richConstraints);
    } catch (err) {
      // Fallback for browsers that reject extended displayMedia audio/windowAudio/systemAudio options.
      if (err && (err.name === "TypeError" || err.name === "OverconstrainedError")) {
        return navigator.mediaDevices.getDisplayMedia({
          video: { ...preset },
          audio: includeAudio
        });
      }
      throw err;
    }
  }

  async function startHosting() {
    el.startShareBtn.disabled = true;
    try {
      const stream = await captureScreen();
      const res = await fetch("/api/rooms", { method: "POST" });
      if (!res.ok) {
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
      setView("host");

      connectHostSignaling();
    } catch (err) {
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
    const entry = { pc, pendingCandidates: [], remoteDescSet: false };
    state.hostPeers.set(peerId, entry);

    state.localStream.getTracks().forEach((track) => {
      pc.addTrack(track, state.localStream);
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
      await entry.pc.setRemoteDescription(new RTCSessionDescription(sdp));
      entry.remoteDescSet = true;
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
    el.viewerMuteBtn.hidden = true;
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
        el.remoteVideo.volume = 1.0;

        const hasAudio = remoteStream.getAudioTracks().length > 0;
        if (hasAudio) {
          el.viewerMuteBtn.hidden = false;
        }
        attemptRemotePlayback(remoteStream);
      };

      pc.onconnectionstatechange = () => {
        if (pc.connectionState === "connected") {
          setViewerStatus("live");
          hideViewerOverlay();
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
      await pc.setLocalDescription(answer);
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
    el.remoteVideo.volume = 1.0;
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

    el.viewerMuteBtn.addEventListener("click", () => {
      el.remoteVideo.muted = !el.remoteVideo.muted;
      state.viewerUserMuted = el.remoteVideo.muted;
      if (!el.remoteVideo.muted) {
        el.remoteVideo.volume = 1.0;
        el.remoteVideo.play().catch(() => {});
      }
      el.unmutePrompt.hidden = true;
      updateMuteButtonUI();
    });

    el.unmutePrompt.addEventListener("click", () => {
      state.viewerUserMuted = false;
      el.remoteVideo.muted = false;
      el.remoteVideo.volume = 1.0;
      el.remoteVideo.play().catch(() => {});
      el.unmutePrompt.hidden = true;
      updateMuteButtonUI();
    });

    el.viewerFitBtn.addEventListener("click", () => {
      const filled = el.viewerStage.classList.toggle("fill-mode");
      el.viewerFitLabel.textContent = filled ? t("fitContain") : t("fitFill");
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

    el.viewerFullscreenBtn.addEventListener("click", async () => {
      try {
        if (document.fullscreenElement) {
          await document.exitFullscreen();
        } else {
          await el.viewerStage.requestFullscreen();
        }
      } catch {
        // Ignore fullscreen errors.
      }
    });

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
    initLang();
    bindEvents();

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
