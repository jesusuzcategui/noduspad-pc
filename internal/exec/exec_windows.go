//go:build windows

package exec

import (
	"errors"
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
	// target is a Start Menu shortcut (.lnk) or exe path from applister,
	// passed as a single argv element — never through cmd.exe/"start",
	// which would shell-interpret metacharacters in target. explorer.exe
	// resolves and runs a .lnk the same way double-clicking it would,
	// without acting as a shell itself.
	cmd := osexec.Command("explorer.exe", target)
	return cmd.Start()
}

func (windowsExecutor) MediaKey(key string) error {
	if !ValidMediaKey(key) {
		return errors.New("unknown media key: " + key)
	}
	return pressMediaKey(key)
}
