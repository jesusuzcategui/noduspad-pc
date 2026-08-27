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

## Linux setup

Media key presses (`play_pause`, `next`, `prev`, `vol_up`, `vol_down`, `mute`)
are sent through the kernel's `uinput` virtual device via the vendored
[`keybd_event`](https://github.com/micmonay/keybd_event) library. On most
distros this requires a one-time setup:

    sudo modprobe uinput
    echo uinput | sudo tee /etc/modules-load.d/uinput.conf

Then grant your user access to `/dev/uinput` via a dedicated group and udev
rule (preferred over `chmod 0666 /dev/uinput`, which makes the device
world-writable and lets any local process inject key events):

    sudo groupadd -f uinput
    sudo usermod -a -G uinput $USER
    echo 'SUBSYSTEM=="misc", KERNEL=="uinput", GROUP="uinput", MODE="0660"' | sudo tee /etc/udev/rules.d/uinput.rules
    sudo udevadm control --reload-rules

**Log out and back in** (or reboot) for the new group membership to take
effect — a shell opened before the `usermod` won't see it.

If the server starts without uinput access, it logs a warning and continues
running with app launching still available; only media key commands fail
until the setup above is done.

**Cross-compiling:** this library uses cgo on Linux, so building for this
platform requires `CGO_ENABLED=1` and a matching C toolchain. Cross-compiling
*to* Windows or macOS *from* this Linux host will not produce a working
binary without an appropriate cross C toolchain configured — plan to build
those targets on/for their native OS.

## Platforms

Linux is the actively developed/tested target. Windows and macOS
implementations exist (app listing, app launch, media keys) but are
unverified — check `internal/exec/exec_windows.go`,
`internal/exec/exec_darwin.go`, `internal/applister/applister_windows.go`,
`internal/applister/applister_darwin.go` for known rough edges before relying
on them.
