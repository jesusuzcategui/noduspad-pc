//go:build linux

package applister

import "testing"

func TestLinuxAppLister_ParsesVisibleApps(t *testing.T) {
	l := &LinuxAppLister{Dirs: []string{"testdata"}}
	apps, err := l.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("List() = %v, want exactly 1 visible app", apps)
	}
	if apps[0].Name != "Discord" {
		t.Errorf("Name = %q, want %q", apps[0].Name, "Discord")
	}
	if apps[0].ID != "discord --start-minimized" {
		t.Errorf("ID = %q, want field codes stripped from Exec=", apps[0].ID)
	}
}
