//go:build darwin

package exec

import (
	"errors"

	"github.com/micmonay/keybd_event"
)

// InitMediaKeys exists so main.go can call it uniformly across platforms.
// Darwin is not affected by finding 1 (the "wait 2s after NewKeyBonding()"
// requirement is Linux/uinput-specific per the vendored library's README),
// so there is nothing to eagerly initialize here.
func InitMediaKeys() error {
	return nil
}

// pressMediaKey sends the OS-level virtual key press for key. key is
// guaranteed valid by the caller (ValidMediaKey checked first).
//
// Not verified on an actual macOS host: added because exec_darwin.go's
// MediaKey calls pressMediaKey, and only a linux-tagged implementation
// existed before this file.
//
// IMPORTANT: Darwin does NOT define media-transport constants at all.
// Verified directly against the vendored source
// (.gopath/pkg/mod/github.com/micmonay/keybd_event@v1.1.2/keybd_darwin.go),
// which defines only (lines 231-233):
//
//	VK_VOLUMEUP      = 0x48
//	VK_VOLUMEDOWN    = 0x49
//	VK_MUTE          = 0x4A
//
// There is no play_pause / next / prev constant anywhere in that file — no
// VK_PLAYPAUSE, VK_NEXTSONG, VK_PREVIOUSSONG, or VK_MEDIA_* equivalent
// exists for Darwin in this library version. vol_up/vol_down/mute use the
// three real constants above; play_pause/next/prev return an explicit
// "not supported" error instead of silently failing or faking success.
func pressMediaKey(key string) error {
	var vk int
	switch key {
	case "vol_up":
		vk = keybd_event.VK_VOLUMEUP
	case "vol_down":
		vk = keybd_event.VK_VOLUMEDOWN
	case "mute":
		vk = keybd_event.VK_MUTE
	case "play_pause", "next", "prev":
		return errors.New("media key " + key + " not supported on macOS")
	default:
		return errors.New("unknown media key: " + key)
	}

	kb, err := keybd_event.NewKeyBonding()
	if err != nil {
		return err
	}
	kb.SetKeys(vk)
	return kb.Launching()
}
