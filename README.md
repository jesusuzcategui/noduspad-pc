# noduspad-pc

Companion server for [NativeStreamDeck](../../../react_native/noduspadv1) — lets
the app open apps and send media keys on this machine over WiFi.

## Run

    go run . --password yourpassword

Or set `NODUSPAD_PASSWORD` instead of `--password`. Defaults to port `7070`;
override with `--port`. Commands are stored at your OS's config dir
(`~/.config/noduspad-pc/commands.json` on Linux).

## Protocol

WebSocket, JSON messages. See
`docs/superpowers/specs/2026-08-27-noduspad-pc-command-server-design.md` in
the `noduspadv1` repo for the full message reference.

## Platforms

Linux is the actively developed/tested target. Windows and macOS
implementations exist (app listing, app launch, media keys) but are
unverified — check `internal/exec/exec_windows.go`,
`internal/exec/exec_darwin.go`, `internal/applister/applister_windows.go`,
`internal/applister/applister_darwin.go` for known rough edges before relying
on them.
