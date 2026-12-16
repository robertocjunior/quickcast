package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/robertocjunior/quickcast/agent/internal/capture"
	"github.com/robertocjunior/quickcast/agent/internal/config"
	"github.com/robertocjunior/quickcast/agent/internal/signaling"
	"github.com/robertocjunior/quickcast/agent/internal/streamer"
	"github.com/robertocjunior/quickcast/agent/internal/winui"
)

var version = "dev"

type agentApp struct {
	cfgPath string
	logger  *slog.Logger

	mu          sync.Mutex
	cfg         config.Config
	tray        *winui.Tray
	settingsSrv *winui.SettingsServer

	live        bool
	room        signaling.Room
	viewerCount int
	audioStatus capture.AudioStatus
	audioCap    *capture.AudioCapturer
	screenCap   *capture.ScreenCapturer
	broadcaster *streamer.Broadcaster
	cancelLive  context.CancelFunc
}

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	background := flag.Bool("background", false, "start silently in background tray")
	configureServer := flag.String("configure-server", "", "save server DNS/URL to config and exit")
	installAuto := flag.Bool("install-autostart", false, "register Windows startup entry and exit")
	uninstallAuto := flag.Bool("uninstall-autostart", false, "remove Windows startup entry and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("quickcast-agent %s\n", version)
		return
	}

	cfgPath, err := config.DefaultPath()
	if err != nil {
		os.Exit(1)
	}

	if *configureServer != "" {
		cfg, _ := config.Load(cfgPath)
		cfg.ServerURL = *configureServer
		if err := config.Save(cfgPath, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "failed to save server URL: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *installAuto {
		if err := winui.SetAutostart(true); err != nil {
			fmt.Fprintf(os.Stderr, "failed to enable autostart: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *uninstallAuto {
		_ = winui.SetAutostart(false)
		return
	}

	capture.InitDPIAwareness()

	mutexHandle, ok, err := winui.AcquireSingleInstance()
	if err != nil || !ok {
		// Another QuickCast Agent instance is already running in the tray.
		return
	}
	defer winui.ReleaseSingleInstance(mutexHandle)

	logger := initLogger(filepath.Dir(cfgPath))

	cfg, err := config.Load(cfgPath)
	if err != nil {
		logger.Warn("failed to load config, using defaults", "err", err)
		cfg = config.Default()
	}

	// Keep Windows startup registry entry synced with user preference (no admin needed).
	_ = winui.SetAutostart(cfg.StartWithWindows)

	app := &agentApp{
		cfgPath: cfgPath,
		logger:  logger,
		cfg:     cfg,
	}

	settingsSrv, err := winui.StartSettingsServer(app)
	if err != nil {
		logger.Error("failed to start local settings server", "err", err)
		os.Exit(1)
	}
	defer settingsSrv.Close()
	app.settingsSrv = settingsSrv

	tray := winui.NewTray(app, settingsSrv.URL())
	app.tray = tray

	// If launched manually for the very first time without a ServerURL configured,
	// open the local Fluent settings page once so the user can enter their DNS.
	if !*background && cfg.ServerURL == "" {
		go func() {
			time.Sleep(400 * time.Millisecond)
			winui.OpenURL(settingsSrv.URL())
		}()
	}

	logger.Info("quickcast-agent started in tray", "version", version, "background", *background)
	if err := tray.Run(); err != nil {
		logger.Error("tray exited with error", "err", err)
		os.Exit(1)
	}
}

func initLogger(dir string) *slog.Logger {
	_ = os.MkdirAll(dir, 0o700)
	logFile, err := os.OpenFile(filepath.Join(dir, "agent.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return slog.New(slog.NewTextHandler(logFile, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

func (a *agentApp) GetConfig() config.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

func (a *agentApp) SaveConfig(cfg config.Config) error {
	clean, err := cfg.Sanitize()
	if err != nil {
		return err
	}
	if err := config.Save(a.cfgPath, clean); err != nil {
		return err
	}
	_ = winui.SetAutostart(clean.StartWithWindows)

	a.mu.Lock()
	a.cfg = clean
	tray := a.tray
	a.mu.Unlock()

	if tray != nil {
		tray.Refresh()
	}
	return nil
}

func (a *agentApp) ListMonitors() []capture.MonitorInfo {
	return capture.EnumMonitors()
}

func (a *agentApp) StatusSnapshot() winui.Snapshot {
	a.mu.Lock()
	defer a.mu.Unlock()
	muted := false
	if a.audioCap != nil {
		muted = a.audioCap.IsMuted()
	}
	return winui.Snapshot{
		Live:          a.live,
		Code:          a.room.Code,
		FormattedCode: a.room.FormattedCode,
		ShortURL:      a.room.ShortURL,
		ViewerCount:   a.viewerCount,
		Muted:         muted,
		AudioStatus:   a.audioStatus,
		Version:       version,
	}
}

func (a *agentApp) StartBroadcast() error {
	a.mu.Lock()
	if a.live {
		a.mu.Unlock()
		return nil
	}
	cfg := a.cfg
	a.mu.Unlock()

	if cfg.ServerURL == "" {
		return errors.New("configure o endereço DNS do servidor QuickCast primeiro")
	}

	ctx, cancel := context.WithCancel(context.Background())

	client := signaling.NewClient(cfg.ServerURL)
	reqCtx, reqCancel := context.WithTimeout(ctx, 15*time.Second)
	serverCfg, err := client.FetchConfig(reqCtx)
	reqCancel()
	if err != nil {
		cancel()
		return fmt.Errorf("não foi possível conectar ao servidor: %w", err)
	}

	roomCtx, roomCancel := context.WithTimeout(ctx, 15*time.Second)
	room, err := client.CreateRoom(roomCtx)
	roomCancel()
	if err != nil {
		cancel()
		return fmt.Errorf("falha ao criar sala de 9 dígitos: %w", err)
	}

	wsCtx, wsCancel := context.WithTimeout(ctx, 15*time.Second)
	hostConn, err := client.ConnectHost(wsCtx, room)
	wsCancel()
	if err != nil {
		cancel()
		return fmt.Errorf("falha ao autenticar sinalização WebRTC: %w", err)
	}

	screenCap := capture.NewScreenCapturer(cfg.MonitorIndex, cfg.Quality)
	audioCap := capture.NewAudioCapturer(cfg.ExcludeDiscord, cfg.ExcludeProcesses, func(st capture.AudioStatus) {
		a.mu.Lock()
		a.audioStatus = st
		tray := a.tray
		a.mu.Unlock()
		if tray != nil {
			tray.Refresh()
		}
	})

	broadcaster, err := streamer.New(serverCfg, hostConn, streamer.Callbacks{
		OnViewerCount: func(count int) {
			a.mu.Lock()
			a.viewerCount = count
			tray := a.tray
			a.mu.Unlock()
			if tray != nil {
				tray.Refresh()
			}
		},
		OnRequestKey: func() {
			screenCap.RequestKeyframe()
		},
		OnSessionClosed: func(sessionErr error) {
			a.onBroadcastEnded(ctx, sessionErr)
		},
	}, a.logger)
	if err != nil {
		hostConn.End()
		cancel()
		return fmt.Errorf("falha ao inicializar WebRTC: %w", err)
	}

	a.mu.Lock()
	a.live = true
	a.room = room
	a.viewerCount = 0
	a.audioStatus = capture.AudioStatus{}
	a.screenCap = screenCap
	a.audioCap = audioCap
	a.broadcaster = broadcaster
	a.cancelLive = cancel
	tray := a.tray
	a.mu.Unlock()

	if cfg.AutoCopyLink && room.ShortURL != "" {
		_ = winui.CopyToClipboard(room.ShortURL)
	}

	go broadcaster.Run(ctx)
	go func() {
		if err := screenCap.Run(ctx, func(data []byte, dur time.Duration) {
			_ = broadcaster.WriteVideoFrame(data, dur)
		}); err != nil {
			a.logger.Error("screen capture stopped with error", "err", err)
			a.StopBroadcast()
		}
	}()
	go audioCap.Run(ctx, func(data []byte, dur time.Duration) {
		_ = broadcaster.WriteAudioFrame(data, dur)
	})

	if tray != nil {
		tray.Refresh()
	}
	a.logger.Info("broadcast started", "code", room.Code, "shortUrl", room.ShortURL, "monitor", screenCap.Monitor().Label())
	return nil
}

func (a *agentApp) onBroadcastEnded(sessionCtx context.Context, err error) {
	a.mu.Lock()
	if !a.live || a.cancelLive == nil {
		a.mu.Unlock()
		return
	}
	cancel := a.cancelLive
	tray := a.tray
	a.live = false
	a.room = signaling.Room{}
	a.viewerCount = 0
	a.audioStatus = capture.AudioStatus{}
	a.screenCap = nil
	a.audioCap = nil
	a.broadcaster = nil
	a.cancelLive = nil
	a.mu.Unlock()

	cancel()
	if tray != nil {
		tray.Refresh()
		if err != nil && sessionCtx.Err() == nil {
			tray.Notify("QuickCast", "A conexão com o servidor foi encerrada.", true)
		}
	}
}

func (a *agentApp) StopBroadcast() {
	a.mu.Lock()
	if !a.live {
		a.mu.Unlock()
		return
	}
	cancel := a.cancelLive
	broadcaster := a.broadcaster
	tray := a.tray
	a.live = false
	a.room = signaling.Room{}
	a.viewerCount = 0
	a.audioStatus = capture.AudioStatus{}
	a.screenCap = nil
	a.audioCap = nil
	a.broadcaster = nil
	a.cancelLive = nil
	a.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if broadcaster != nil {
		broadcaster.Close()
	}
	if tray != nil {
		tray.Refresh()
	}
	a.logger.Info("broadcast stopped")
}

func (a *agentApp) ToggleMute() {
	a.mu.Lock()
	ac := a.audioCap
	tray := a.tray
	a.mu.Unlock()
	if ac != nil {
		ac.SetMuted(!ac.IsMuted())
		if tray != nil {
			tray.Refresh()
		}
	}
}

func (a *agentApp) CopyLink() error {
	a.mu.Lock()
	url := a.room.ShortURL
	a.mu.Unlock()
	if url == "" {
		return errors.New("nenhuma transmissão ativa")
	}
	return winui.CopyToClipboard(url)
}

func (a *agentApp) Quit() {
	a.StopBroadcast()
	a.mu.Lock()
	tray := a.tray
	a.mu.Unlock()
	if tray != nil {
		tray.Close()
	}
}
