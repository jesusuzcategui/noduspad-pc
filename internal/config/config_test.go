package config

import "testing"

func TestLoad_Defaults(t *testing.T) {
	cfg, err := Load([]string{"--password", "secret"}, func(string) string { return "" })
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Port != 7070 {
		t.Errorf("Port = %d, want 7070", cfg.Port)
	}
	if cfg.Password != "secret" {
		t.Errorf("Password = %q, want %q", cfg.Password, "secret")
	}
	if cfg.CommandsPath == "" {
		t.Error("CommandsPath should default to a non-empty path")
	}
}

func TestLoad_PortOverride(t *testing.T) {
	cfg, err := Load([]string{"--port", "8080", "--password", "secret"}, func(string) string { return "" })
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}
}

func TestLoad_PasswordFromEnv(t *testing.T) {
	getenv := func(key string) string {
		if key == "NODUSPAD_PASSWORD" {
			return "envsecret"
		}
		return ""
	}
	cfg, err := Load([]string{}, getenv)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Password != "envsecret" {
		t.Errorf("Password = %q, want %q", cfg.Password, "envsecret")
	}
}

func TestLoad_MissingPassword(t *testing.T) {
	_, err := Load([]string{}, func(string) string { return "" })
	if err == nil {
		t.Fatal("expected error when no password is provided")
	}
}

func TestLoad_CommandsPathOverride(t *testing.T) {
	cfg, err := Load([]string{"--password", "x", "--commands-file", "/tmp/custom.json"}, func(string) string { return "" })
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.CommandsPath != "/tmp/custom.json" {
		t.Errorf("CommandsPath = %q, want %q", cfg.CommandsPath, "/tmp/custom.json")
	}
}
