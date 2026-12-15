// Command quickcast-audio is the optional Windows companion of QuickCast. It
// captures everything the PC plays except Discord and hands the PCM to the
// QuickCast page over a loopback-only WebSocket. The page turns it into a
// regular WebRTC track, so the media itself stays peer to peer.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"time"
)

// The page looks for the helper on this port; keep in sync with helper-audio.js.
const listenAddr = "127.0.0.1:47810"

const defaultExclude = "Discord.exe,DiscordPTB.exe,DiscordCanary.exe,DiscordDevelopment.exe,Vesktop.exe"

var version = "dev"

func main() {
	log.SetFlags(log.Ltime)
	exclude := flag.String("exclude", defaultExclude, "comma-separated executables to keep out of the capture; only one running application is excluded at a time")
	origins := flag.String("origin", "", "comma-separated site origins to trust without asking, e.g. https://cast.example.com")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}
	if err := run(splitList(*exclude), splitList(*origins)); err != nil {
		log.Printf("erro: %v", err)
		alert("QuickCast Audio", err.Error())
		os.Exit(1)
	}
}

func run(exclude, origins []string) error {
	if err := checkSupported(); err != nil {
		return err
	}
	storePath := ""
	if dir, err := os.UserConfigDir(); err == nil {
		storePath = filepath.Join(dir, "QuickCast", "origins.json")
	}
	approver := newApprover(storePath, origins, askOrigin)

	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return fmt.Errorf("não foi possível abrir %s (o QuickCast Audio já está aberto?): %w", listenAddr, err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	srv := &http.Server{
		Handler:           newHelper(ctx, approver, exclude, capture),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()

	log.Printf("QuickCast Audio %s pronto. Deixe esta janela aberta durante a transmissão.", version)
	log.Printf("Fora da captura: %s", strings.Join(exclude, ", "))
	if err := srv.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	for part := range strings.SplitSeq(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
