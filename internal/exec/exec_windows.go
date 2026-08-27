//go:build windows

package exec

import (
	"errors"
	"os"
	osexec "os/exec"
	"strings"
)

func New() Executor {
	return windowsExecutor{}
}

type windowsExecutor struct{}

func (windowsExecutor) LaunchApp(target string) error {
	if strings.TrimSpace(target) == "" {
		return errors.New("empty launch target")
	}
	// explorer.exe launches successfully regardless of whether target
	// actually exists, so stat it first — otherwise a deleted app's command
	// would falsely report execute_ok.
	if _, err := os.Stat(target); err != nil {
		return err
	}
	// target is a Start Menu shortcut (.lnk) or exe path from applister,
	// passed as a single argv element — never through cmd.exe/"start",
	// which would shell-interpret metacharacters in target. explorer.exe
	// resolves and runs a .lnk the same way double-clicking it would,
	// without acting as a shell itself.
	cmd := osexec.Command("explorer.exe", target)
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reap the child when it exits so it doesn't sit as a zombie process
	// table entry for the rest of the server's lifetime.
	go func() { _ = cmd.Wait() }()
	return nil
}

func (windowsExecutor) MediaKey(key string) error {
	if !ValidMediaKey(key) {
		return errors.New("unknown media key: " + key)
	}
	return pressMediaKey(key)
}
