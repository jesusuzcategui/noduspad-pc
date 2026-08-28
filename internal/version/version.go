// Package version holds the app's release version, set at build time.
package version

// Version is injected via -ldflags "-X noduspad-pc/internal/version.Version=X.Y.Z"
// by the release CI (derived from the pushed git tag). Local/unreleased
// builds (plain `go build`/`go run`) keep the "dev" default.
var Version = "dev"
