//go:build linux

package exec

import "testing"

func TestLinuxExecutor_LaunchApp_EmptyTarget(t *testing.T) {
	e := linuxExecutor{}
	if err := e.LaunchApp(""); err == nil {
		t.Fatal("expected error launching an empty target")
	}
}
