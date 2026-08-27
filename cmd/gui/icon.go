// cmd/gui/icon.go
package main

import (
	_ "embed"

	"fyne.io/fyne/v2"
)

// iconBytes embeds cmd/gui/icon.png at build time so the window/taskbar
// icon no longer depends on the process's current working directory —
// fyne.LoadResourceFromPath("icon.png") only resolved when the binary was
// launched from the repo root, and silently produced no icon otherwise.
//
//go:embed icon.png
var iconBytes []byte

// appIcon returns the embedded icon as a static Fyne resource.
func appIcon() fyne.Resource {
	return fyne.NewStaticResource("icon.png", iconBytes)
}
