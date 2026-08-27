package guiconfig

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	Port     int    `json:"port"`
	Password string `json:"password"`
}

// DefaultPath returns ~/.config/noduspad-pc/config.json (or the OS
// equivalent) — the same base directory internal/store already uses for
// commands.json, so this plan doesn't introduce a second config location.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "noduspad-pc", "config.json"), nil
}

// Load returns the zero-value Config (never an error) when the file is
// missing or corrupt — the GUI and CLI both treat "no saved config" the
// same as "config exists but unreadable": start from empty fields.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, nil
	}
	return cfg, nil
}

// LogPath returns the logs/server.log path that sits alongside cfgPath's
// directory — the single place both the CLI (main.go) and the GUI
// (cmd/gui/main.go) resolve the shared event log, so the two don't each
// re-implement the same filepath.Join.
func LogPath(cfgPath string) string {
	return filepath.Join(filepath.Dir(cfgPath), "logs", "server.log")
}

func Save(path string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
