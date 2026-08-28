// main.go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/applog"
	"noduspad-pc/internal/config"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/guiconfig"
	"noduspad-pc/internal/store"
	"noduspad-pc/internal/version"
	"noduspad-pc/internal/ws"
)

func main() {
	// Checked before config.Load (which requires a password) so --version
	// works standalone, with no other flags/env needed.
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Printf("noduspad-pc %s\n", version.Version)
		return
	}

	cfg, err := config.Load(os.Args[1:], os.Getenv)
	guiPath, guiPathErr := guiconfig.DefaultPath()

	// Load the GUI's saved config once, up front — both the password and
	// port fallbacks below need it. guiconfig.Load never errors (it
	// returns a zero-value Config for a missing/corrupt file), so
	// haveGUICfg just tracks whether DefaultPath() itself resolved.
	var guiCfg guiconfig.Config
	haveGUICfg := false
	if guiPathErr == nil {
		if gc, lerr := guiconfig.Load(guiPath); lerr == nil {
			guiCfg = gc
			haveGUICfg = true
		}
	}

	if err != nil {
		// No password via flag/env — try the GUI's saved config before
		// giving up. Flags/env still win when present: fallbackArgs starts
		// from the original os.Args[1:] and only appends --password, so any
		// --port/--commands-file the user already gave (and env-derived
		// values baked into cfg's flag defaults) are preserved. Re-running
		// config.Load (rather than hand-building a Config here) reuses its
		// own default-path resolution for CommandsPath instead of
		// duplicating that logic.
		if haveGUICfg && guiCfg.Password != "" {
			fallbackArgs := append(append([]string{}, os.Args[1:]...), "--password", guiCfg.Password)
			if fcfg, ferr := config.Load(fallbackArgs, os.Getenv); ferr == nil {
				cfg = fcfg
				err = nil
			}
		}
	}
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Same fallback layer for --port: config.Load always resolves a usable
	// Port (7070 by default), so PortExplicit is the only way to tell
	// "user didn't pass --port" from "user passed --port 7070". When it
	// wasn't given explicitly, prefer the GUI's saved port; if that's also
	// unset, cfg.Port already holds config.Load's own default.
	if !cfg.PortExplicit && haveGUICfg && guiCfg.Port != 0 {
		cfg.Port = guiCfg.Port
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

	// Reuse the same event log the GUI writes to (Task 4/5): a
	// logs/server.log sibling to config.json's directory, opened once at
	// startup. Failure to open it is a silent no-op — the event log is a
	// convenience, not load-bearing for the server's actual function.
	var logger *applog.Logger
	if guiPathErr == nil {
		logPath := guiconfig.LogPath(guiPath)
		l, lerr := applog.New(logPath)
		if lerr != nil {
			log.Printf("warning: event log unavailable: %v", lerr)
		} else {
			logger = l
			defer logger.Close()
		}
	}

	var onEvent func(kind, detail string)
	if logger != nil {
		onEvent = func(kind, detail string) {
			logger.Log(applog.Event{Time: time.Now(), Kind: kind, Detail: detail})
		}
	}

	srv := ws.NewServer(cfg.Password, st, apps, ex, onEvent)

	addr := ":" + strconv.Itoa(cfg.Port)
	log.Printf("noduspad-pc listening on %s (commands: %s)", addr, cfg.CommandsPath)
	if err := http.ListenAndServe(addr, srv); err != nil {
		// log.Fatal calls os.Exit, which skips deferred calls — closing the
		// logger explicitly here (instead of relying on the defer above)
		// means this exit path doesn't silently drop it. Writes are
		// unbuffered so no data was ever at risk; this is purely about not
		// leaving a defer that looks load-bearing on a path where it never
		// runs.
		if logger != nil {
			logger.Close()
		}
		log.Fatal(err)
	}
}
