//go:build linux

package exec

import (
	"errors"
	osexec "os/exec"
	"strings"
)

// New returns the Executor for the current OS.
func New() Executor {
	return linuxExecutor{}
}

type linuxExecutor struct{}

func (linuxExecutor) LaunchApp(target string) error {
	// target is the app's Exec= entry with field codes already stripped by
	// applister, split into argv directly — never through a shell. target
	// comes from the WS "execute" payload's resolved command.Target, so it
	// must never reach a shell interpreter: that would turn any shell
	// metacharacter smuggled into a stored command into command injection.
	fields := strings.Fields(target)
	if len(fields) == 0 {
		return errors.New("empty launch target")
	}
	cmd := osexec.Command(fields[0], fields[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	// Reap the child when it exits so it doesn't sit as a zombie process
	// table entry for the rest of the server's lifetime.
	go func() { _ = cmd.Wait() }()
	return nil
}

func (linuxExecutor) MediaKey(key string) error {
	if !ValidMediaKey(key) {
		return errors.New("unknown media key: " + key)
	}
	return pressMediaKey(key)
}
