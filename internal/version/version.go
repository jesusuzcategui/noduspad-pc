// Package version holds the app's release version, set at build time.
package version

// Version is set at release-build time from the pushed git tag. The darwin
// CI job injects it via `go build -ldflags "-X ...Version=X.Y.Z"`; the
// linux/windows jobs go through fyne-cross, whose own -ldflags passthrough
// mangles a -X value with an embedded space, so those instead `sed` this
// literal "dev" string to the real version before building (see
// .github/workflows/release.yml). Local/unreleased builds (plain
// `go build`/`go run`) keep the "dev" default.
var Version = "dev"
