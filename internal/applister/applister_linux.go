//go:build linux

package applister

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// LinuxAppLister discovers launchable applications by scanning the standard
// XDG .desktop-entry directories.
type LinuxAppLister struct {
	Dirs []string
}

// New returns the AppLister for the current OS.
func New() AppLister {
	return NewLinux()
}

// NewLinux returns a LinuxAppLister pointed at the standard system and
// per-user XDG application directories.
func NewLinux() *LinuxAppLister {
	home, _ := os.UserHomeDir()
	return &LinuxAppLister{Dirs: []string{
		"/usr/share/applications",
		filepath.Join(home, ".local/share/applications"),
	}}
}

func (l *LinuxAppLister) List() ([]App, error) {
	seen := map[string]bool{}
	var apps []App
	for _, dir := range l.Dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".desktop") {
				continue
			}
			app, ok := parseDesktopFile(filepath.Join(dir, e.Name()))
			if !ok || seen[app.ID] {
				continue
			}
			seen[app.ID] = true
			apps = append(apps, app)
		}
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })
	return apps, nil
}

func parseDesktopFile(path string) (App, bool) {
	f, err := os.Open(path)
	if err != nil {
		return App{}, false
	}
	defer f.Close()

	var name, execLine string
	hidden := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "Name=") && name == "":
			name = strings.TrimPrefix(line, "Name=")
		case strings.HasPrefix(line, "Exec=") && execLine == "":
			execLine = stripFieldCodes(strings.TrimPrefix(line, "Exec="))
		case line == "NoDisplay=true" || line == "Hidden=true":
			hidden = true
		}
	}
	if hidden || name == "" || execLine == "" {
		return App{}, false
	}
	return App{ID: execLine, Name: name}, true
}

func stripFieldCodes(execLine string) string {
	fields := strings.Fields(execLine)
	out := fields[:0]
	for _, f := range fields {
		if strings.HasPrefix(f, "%") {
			continue
		}
		out = append(out, f)
	}
	return strings.Join(out, " ")
}
