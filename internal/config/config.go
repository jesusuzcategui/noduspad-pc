package config

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
)

type Config struct {
	Port         int
	Password     string
	CommandsPath string
	// PortExplicit reports whether --port was passed explicitly on the
	// command line. Port always carries a usable value (7070 by default),
	// so callers that want to apply their own fallback default only when
	// the user didn't choose a port themselves (e.g. main.go falling back
	// to the GUI's saved port) can't tell "default" from "explicitly typed
	// --port 7070" by looking at Port alone — they need this flag instead.
	PortExplicit bool
}

// DefaultCommandsPath returns the OS config dir default for commands.json
// (os.UserConfigDir()/noduspad-pc/commands.json). It's exported so callers
// that need this default outside of Load's flag-parsing flow — e.g.
// cmd/gui/main.go, which never invokes the CLI flag set — resolve the same
// path instead of re-implementing this filepath.Join themselves.
func DefaultCommandsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "noduspad-pc", "commands.json"), nil
}

// Load parses server config from CLI args, falling back to the
// NODUSPAD_PASSWORD env var for the password. getenv is injected so tests
// don't depend on process-global environment state.
func Load(args []string, getenv func(string) string) (Config, error) {
	fs := flag.NewFlagSet("nodospad-pc", flag.ContinueOnError)
	port := fs.Int("port", 7070, "WebSocket listen port")
	password := fs.String("password", getenv("NODUSPAD_PASSWORD"), "shared password clients must send on connect")
	commandsPath := fs.String("commands-file", "", "path to commands.json (default: OS config dir)")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if *password == "" {
		return Config{}, errors.New("password required: set --password or NODUSPAD_PASSWORD")
	}

	path := *commandsPath
	if path == "" {
		defaultPath, err := DefaultCommandsPath()
		if err != nil {
			return Config{}, err
		}
		path = defaultPath
	}

	portExplicit := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portExplicit = true
		}
	})

	return Config{Port: *port, Password: *password, CommandsPath: path, PortExplicit: portExplicit}, nil
}
