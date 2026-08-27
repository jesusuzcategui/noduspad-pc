// main.go
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/config"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/store"
	"noduspad-pc/internal/ws"
)

func main() {
	cfg, err := config.Load(os.Args[1:], os.Getenv)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	st := store.New(cfg.CommandsPath)
	ex := exec.New()
	apps := applister.New()

	// Eagerly initialize the media key device (including the mandatory ~2s
	// uinput warm-up on Linux) at startup instead of lazily on first press,
	// so a missing/unreadable /dev/uinput is reported here with an
	// actionable message instead of surfacing later as a silently dropped
	// button press. Not fatal: launch_app commands don't depend on it, so a
	// host without working uinput permissions can still run the server for
	// app launching alone.
	if err := exec.InitMediaKeys(); err != nil {
		log.Printf("warning: media keys unavailable: %v", err)
	}

	srv := ws.NewServer(cfg.Password, st, apps, ex, nil)

	addr := ":" + strconv.Itoa(cfg.Port)
	log.Printf("noduspad-pc listening on %s (commands: %s)", addr, cfg.CommandsPath)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatal(err)
	}
}
