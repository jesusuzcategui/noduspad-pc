//go:build darwin

package exec

import (
	"errors"
	"os"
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
	// `open` launches successfully regardless of whether target actually
	// exists, so stat it first — otherwise a deleted app's command would
	// falsely report execute_ok.
	if _, err := os.Stat(target); err != nil {
		return err
	}
	// target is an .app bundle path from applister; `open` launches it the
	// same way Finder/Launchpad would.
	cmd := osexec.Command("open", target)
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reap the child when it exits so it doesn't sit as a zombie process
	// table entry for the rest of the server's lifetime.
	go func() { _ = cmd.Wait() }()
	return nil
}

func (darwinExecutor) MediaKey(key string) error {
	if !ValidMediaKey(key) {
		return errors.New("unknown media key: " + key)
	}
	return pressMediaKey(key)
}
