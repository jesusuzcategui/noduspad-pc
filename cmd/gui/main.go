// cmd/gui/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/applog"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/guiconfig"
	"noduspad-pc/internal/store"
	"noduspad-pc/internal/ws"
)

// defaultCommandsPath mirrors the same os.UserConfigDir()-based default that
// internal/config.Load uses for the CLI's --commands-file flag, so the GUI
// and CLI resolve commands.json to the same location when neither overrides
// it explicitly.
func defaultCommandsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "noduspad-pc", "commands.json"), nil
}

func main() {
	s := pickStrings()

	// Resolve the server.log path once at startup — a sibling "logs"
	// directory next to config.json's directory, both under the guiconfig
	// base dir (os.UserConfigDir()+"noduspad-pc") — and open the logger
	// before the window is even shown, so early connection/auth events
	// aren't lost before the first "Iniciar" press.
	cfgPath, err := guiconfig.DefaultPath()
	if err != nil {
		// Degrade gracefully (rare: no $HOME/$XDG_CONFIG_HOME) — same
		// posture as the applog.New failure below: warn, keep going with
		// blank fields and no persisted config/log path, rather than
		// crashing the whole app over a missing config dir.
		log.Printf("warning: guiconfig path unavailable: %v", err)
	}

	var logger *applog.Logger
	if cfgPath != "" {
		logPath := filepath.Join(filepath.Dir(cfgPath), "logs", "server.log")
		logger, err = applog.New(logPath)
		if err != nil {
			log.Printf("warning: event log unavailable: %v", err)
		}
	}
	if logger != nil {
		defer logger.Close()
	}

	a := app.New()
	a.Settings().SetTheme(noduspadTheme{})
	if icon, err := fyne.LoadResourceFromPath("icon.png"); err == nil {
		a.SetIcon(icon)
	}
	w := a.NewWindow(s.Title)

	cfg, _ := guiconfig.Load(cfgPath)

	portEntry := widget.NewEntry()
	if cfg.Port != 0 {
		portEntry.SetText(strconv.Itoa(cfg.Port))
	} else {
		portEntry.SetPlaceHolder("7070")
	}

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetText(cfg.Password)

	statusLabel := widget.NewLabel(s.StatusIdle)
	eventsList := widget.NewMultiLineEntry()
	eventsList.Disable() // read-only display, not an input

	var httpServer *http.Server

	toggleButton := widget.NewButton(s.Start, nil)

	appendEvent := func(kind, detail string) {
		// onEvent is invoked by internal/ws.Server from the per-connection
		// HTTP goroutine, not Fyne's main loop — Fyne 2.8.1 requires
		// fyne.Do() to wrap any UI mutation made from a background
		// goroutine (see fyne.Do doc: "required when a background process
		// wishes to adjust graphical elements").
		fyne.Do(func() {
			line := fmt.Sprintf("%s %s %s\n", time.Now().Format("15:04:05"), kind, detail)
			eventsList.SetText(eventsList.Text + line)
		})
		if logger != nil {
			logger.Log(applog.Event{Time: time.Now(), Kind: kind, Detail: detail})
		}
	}

	start := func() {
		password := passwordEntry.Text
		if password == "" {
			return // button is also disabled in this case, this is a defensive no-op
		}
		port, err := strconv.Atoi(portEntry.Text)
		if err != nil || port <= 0 {
			port = 7070
		}

		// Config save failure surfaces inline but must not block starting
		// the server — per spec, "status shows an error inline, but the
		// server still starts". saveWarning is folded into the running
		// status text set further down so both are visible; a save
		// failure is transient UI feedback, not fatal.
		saveWarning := ""
		if err := guiconfig.Save(cfgPath, guiconfig.Config{Port: port, Password: password}); err != nil {
			saveWarning = fmt.Sprintf(s.StatusError, err.Error()) + " "
		}

		commandsPath, err := defaultCommandsPath()
		if err != nil {
			statusLabel.SetText(fmt.Sprintf(s.StatusError, err.Error()))
			return
		}

		st := store.New(commandsPath)
		ex := exec.New()
		apps := applister.New()

		srv := ws.NewServer(password, st, apps, ex, appendEvent)
		httpServer = &http.Server{Addr: ":" + strconv.Itoa(port), Handler: srv, ReadHeaderTimeout: 10 * time.Second}

		go func() {
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				// Runs on the ListenAndServe goroutine, not Fyne's main
				// loop — wrap UI mutations in fyne.Do() (same requirement
				// as appendEvent above). Also reset httpServer to nil here:
				// without it, toggleButton.OnTapped still sees a non-nil
				// httpServer after a bind failure and calls stop() (a
				// no-op) instead of start() on the next click.
				fyne.Do(func() {
					statusLabel.SetText(fmt.Sprintf(s.StatusError, err.Error()))
					toggleButton.SetText(s.Start)
					httpServer = nil
				})
			}
		}()

		statusLabel.SetText(saveWarning + fmt.Sprintf(s.StatusRunning, port))
		toggleButton.SetText(s.Stop)
	}

	stop := func() {
		if httpServer != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = httpServer.Shutdown(ctx)
			httpServer = nil
		}
		statusLabel.SetText(s.StatusIdle)
		toggleButton.SetText(s.Start)
	}

	toggleButton.OnTapped = func() {
		if httpServer == nil {
			start()
		} else {
			stop()
		}
	}

	updateButtonEnabled := func() {
		if passwordEntry.Text == "" {
			toggleButton.Disable()
		} else {
			toggleButton.Enable()
		}
	}
	passwordEntry.OnChanged = func(string) { updateButtonEnabled() }
	updateButtonEnabled()

	content := container.NewVBox(
		widget.NewLabel(s.Port),
		portEntry,
		widget.NewLabel(s.Password),
		passwordEntry,
		toggleButton,
		statusLabel,
		widget.NewLabel(s.Events),
		container.NewVScroll(eventsList),
	)

	w.SetContent(content)
	w.SetCloseIntercept(func() {
		stop()
		w.Close()
	})
	w.Resize(fyne.NewSize(420, 520))
	w.ShowAndRun()
}
