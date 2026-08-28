// cmd/gui/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/applog"
	"noduspad-pc/internal/config"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/guiconfig"
	"noduspad-pc/internal/store"
	"noduspad-pc/internal/version"
	"noduspad-pc/internal/ws"
)

// appID is passed to app.NewWithID so the Wayland compositor's window
// manager (KDE/KWin) can resolve this window's taskbar icon by matching
// this ID against an installed .desktop file's StartupWMClass — Fyne's
// runtime SetIcon calls alone don't set the taskbar icon under Wayland,
// only the window-manager's app_id -> .desktop lookup does.
const appID = "com.noduspadpc.gui"

// maxEventLines bounds the events panel to roughly the spec's "last ~20
// lines" — eventsLines is a ring of at most this many entries, so
// appendEvent's SetText rebuild stays O(20) per call instead of growing
// unbounded (and O(n^2) over a session) like the previous
// eventsList.Text+line concatenation did.
const maxEventLines = 20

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
		logPath := guiconfig.LogPath(cfgPath)
		logger, err = applog.New(logPath)
		if err != nil {
			log.Printf("warning: event log unavailable: %v", err)
		}
	}
	if logger != nil {
		defer logger.Close()
	}

	a := app.NewWithID(appID)
	a.Settings().SetTheme(noduspadTheme{})
	a.SetIcon(appIcon())
	w := a.NewWindow(fmt.Sprintf("%s v%s", s.Title, version.Version))
	w.SetIcon(appIcon())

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
	// saveWarningLabel is a distinct label from statusLabel so a
	// guiconfig.Save failure and a later server-bind failure can both be
	// visible at once — folding both into statusLabel's single StatusError
	// format string produced a garbled concatenated message, and a bind
	// failure would silently clobber an earlier save warning.
	saveWarningLabel := widget.NewLabel("")
	saveWarningLabel.Hide()
	eventsList := widget.NewMultiLineEntry()
	eventsList.Disable() // read-only display, not an input

	// eventsLines is a bounded ring (see maxEventLines) backing eventsList's
	// text — appendEvent rebuilds SetText from this slice's joined content
	// each call instead of the previous unbounded eventsList.Text+line
	// concatenation, which grew memory and rebuild cost without limit over
	// a session.
	var eventsLines []string

	var httpServer *http.Server
	var wsServer *ws.Server

	toggleButton := widget.NewButton(s.Start, nil)

	appendEvent := func(kind, detail string) {
		// onEvent is invoked by internal/ws.Server from the per-connection
		// HTTP goroutine, not Fyne's main loop — Fyne 2.8.1 requires
		// fyne.Do() to wrap any UI mutation made from a background
		// goroutine (see fyne.Do doc: "required when a background process
		// wishes to adjust graphical elements").
		fyne.Do(func() {
			line := fmt.Sprintf("%s %s %s", time.Now().Format("15:04:05"), kind, detail)
			eventsLines = append(eventsLines, line)
			if len(eventsLines) > maxEventLines {
				eventsLines = eventsLines[len(eventsLines)-maxEventLines:]
			}
			eventsList.SetText(strings.Join(eventsLines, "\n"))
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

		// Eagerly initialize the media key device (including the mandatory
		// ~2s uinput warm-up on Linux) here rather than lazily on the
		// first press, mirroring main.go's InitMediaKeys call at CLI
		// startup — otherwise the GUI silently defers that warm-up to a WS
		// handler goroutine on the user's first media-key press, and a
		// permission failure would surface only as a silently-failed press
		// with no diagnostic. init is guarded by sync.Once, so repeated
		// start() calls across Stop/Start cycles are cheap after the first.
		if err := exec.InitMediaKeys(); err != nil {
			log.Printf("warning: media keys unavailable: %v", err)
			appendEvent("media_keys_warning", err.Error())
		}

		// Config save failure surfaces inline but must not block starting
		// the server — per spec, "status shows an error inline, but the
		// server still starts". It's shown in its own label (see
		// saveWarningLabel above) so it can't be dropped by a later
		// server-bind failure overwriting statusLabel.
		if err := guiconfig.Save(cfgPath, guiconfig.Config{Port: port, Password: password}); err != nil {
			saveWarningLabel.SetText(fmt.Sprintf(s.StatusSaveWarning, err.Error()))
			saveWarningLabel.Show()
		} else {
			saveWarningLabel.Hide()
		}

		commandsPath, err := config.DefaultCommandsPath()
		if err != nil {
			statusLabel.SetText(fmt.Sprintf(s.StatusError, err.Error()))
			return
		}

		st := store.New(commandsPath)
		ex := exec.New()
		apps := applister.New()

		srv := ws.NewServer(password, st, apps, ex, appendEvent)
		wsServer = srv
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
					wsServer = nil
				})
			}
		}()

		statusLabel.SetText(fmt.Sprintf(s.StatusRunning, port))
		toggleButton.SetText(s.Stop)
	}

	stop := func() {
		if httpServer != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = httpServer.Shutdown(ctx)
			httpServer = nil
		}
		if wsServer != nil {
			// http.Server.Shutdown does not close hijacked connections
			// (gorilla/websocket's Upgrade hijacks the underlying TCP
			// conn for each WS client), so without this, a live-connected
			// client can keep executing commands against the stopped
			// server, and its per-connection goroutine keeps calling
			// appendEvent -> fyne.Do even after the window closes.
			// CloseAll force-closes every tracked connection so those read
			// loops return and their goroutines exit.
			wsServer.CloseAll()
			wsServer = nil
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

	// Border layout (not VBox) so the events scroll area gets all the
	// window's remaining vertical space instead of shrinking to its
	// natural minimum height inside a plain top-to-bottom stack.
	topSection := container.NewVBox(
		widget.NewLabel(s.Port),
		portEntry,
		widget.NewLabel(s.Password),
		passwordEntry,
		toggleButton,
		statusLabel,
		saveWarningLabel,
		widget.NewLabel(s.Events),
	)
	eventsScroll := container.NewVScroll(eventsList)
	content := container.NewBorder(topSection, nil, nil, nil, eventsScroll)

	w.SetContent(content)
	w.SetCloseIntercept(func() {
		stop()
		w.Close()
	})
	w.Resize(fyne.NewSize(420, 620))
	w.ShowAndRun()
}
