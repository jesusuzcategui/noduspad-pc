//go:build darwin

package exec

import (
	"errors"
	osexec "os/exec"
	"strings"
)

func New() Executor {
	return darwinExecutor{}
}

type darwinExecutor struct{}

func (darwinExecutor) LaunchApp(target string) error {
	if strings.TrimSpace(target) == "" {
		return errors.New("empty launch target")
	}
	// target is an .app bundle path from applister; `open` launches it the
	// same way Finder/Launchpad would.
	cmd := osexec.Command("open", target)
	return cmd.Start()
}

func (darwinExecutor) MediaKey(key string) error {
	if !ValidMediaKey(key) {
		return errors.New("unknown media key: " + key)
	}
	return pressMediaKey(key)
}
