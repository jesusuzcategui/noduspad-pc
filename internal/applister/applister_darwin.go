//go:build darwin

package applister

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func New() AppLister {
	return &DarwinAppLister{Dirs: []string{"/Applications", homeApplications()}}
}

func homeApplications() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Applications")
}

type DarwinAppLister struct {
	Dirs []string
}

func (l *DarwinAppLister) List() ([]App, error) {
	var apps []App
	for _, dir := range l.Dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".app") {
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".app")
			apps = append(apps, App{ID: filepath.Join(dir, e.Name()), Name: name})
		}
	}
	sort.Slice(apps, func(i, j int) bool { return apps[i].Name < apps[j].Name })
	return apps, nil
}
