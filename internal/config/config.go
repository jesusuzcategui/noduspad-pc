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
		dir, err := os.UserConfigDir()
		if err != nil {
			return Config{}, err
		}
		path = filepath.Join(dir, "noduspad-pc", "commands.json")
	}

	return Config{Port: *port, Password: *password, CommandsPath: path}, nil
}
