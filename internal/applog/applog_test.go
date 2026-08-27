package applog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNew_CreatesParentDir(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "server.log")
	l, err := New(path)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	defer l.Close()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("expected log file to exist at %s: %v", path, err)
	}
}

func TestLog_WritesExpectedLineFormat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.log")
	l, err := New(path)
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}
	fixedTime := time.Date(2026, 8, 27, 20, 14, 3, 0, time.UTC)
	l.Log(Event{Time: fixedTime, Kind: "connection", Detail: "client=1.2.3.4:5"})
	l.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}
	line := strings.TrimSpace(string(data))
	if !strings.Contains(line, "connection") || !strings.Contains(line, "client=1.2.3.4:5") {
		t.Errorf("log line = %q, want it to contain kind and detail", line)
	}
	if !strings.HasPrefix(line, fixedTime.Format(time.RFC3339)) {
		t.Errorf("log line = %q, want RFC3339 timestamp prefix", line)
	}
}

func TestLog_AppendsMultipleEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.log")
	l, _ := New(path)
	l.Log(Event{Time: time.Now(), Kind: "connection", Detail: "a"})
	l.Log(Event{Time: time.Now(), Kind: "connection", Detail: "b"})
	l.Close()

	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Errorf("got %d lines, want 2", len(lines))
	}
}

func TestLog_AfterCloseDoesNotPanic(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.log")
	l, _ := New(path)
	l.Close()
	l.Log(Event{Time: time.Now(), Kind: "connection", Detail: "after close"})
	// No assertion needed beyond "did not panic" — the test itself failing
	// via panic is the failure mode this guards against.
}

func TestNew_UnwritablePathReturnsError(t *testing.T) {
	// A path under a file (not a directory) can never be created.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}
	_, err := New(filepath.Join(blocker, "server.log"))
	if err == nil {
		t.Fatal("expected an error creating a log file under a non-directory path")
	}
}
