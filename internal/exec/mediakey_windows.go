//go:build windows

package exec

import "github.com/micmonay/keybd_event"

// InitMediaKeys exists so main.go can call it uniformly across platforms.
// Windows is not affected by finding 1 (the "wait 2s after NewKeyBonding()"
// requirement is Linux/uinput-specific per the vendored library's README),
// so there is nothing to eagerly initialize here.
func InitMediaKeys() error {
	return nil
}

// pressMediaKey sends the OS-level virtual key press for key. key is
// guaranteed valid by the caller (ValidMediaKey checked first).
//
// Not verified on an actual Windows host: added because exec_windows.go's
// MediaKey calls pressMediaKey, and only a linux-tagged implementation
// existed before this file.
//
// IMPORTANT: Windows does NOT share Linux's constant names. Verified
// directly against the vendored source
// (.gopath/pkg/mod/github.com/micmonay/keybd_event@v1.1.2/keybd_windows.go),
// which defines (lines 275-281):
//
//	VK_VOLUME_MUTE         = 0xAD + 0xFFF
//	VK_VOLUME_DOWN         = 0xAE + 0xFFF
//	VK_VOLUME_UP           = 0xAF + 0xFFF
//	VK_MEDIA_NEXT_TRACK    = 0xB0 + 0xFFF
//	VK_MEDIA_PREV_TRACK    = 0xB1 + 0xFFF
//	VK_MEDIA_STOP          = 0xB2 + 0xFFF
//	VK_MEDIA_PLAY_PAUSE    = 0xB3 + 0xFFF
//
// There are no VK_PLAYPAUSE / VK_NEXTSONG / VK_PREVIOUSSONG / VK_VOLUMEUP /
// VK_VOLUMEDOWN / VK_MUTE constants on Windows — those names only exist in
// keybd_linux.go. Use the real Windows names below.
func pressMediaKey(key string) error {
	kb, err := keybd_event.NewKeyBonding()
	if err != nil {
		return err
	}

	var vk int
	switch key {
	case "play_pause":
		vk = keybd_event.VK_MEDIA_PLAY_PAUSE
	case "next":
		vk = keybd_event.VK_MEDIA_NEXT_TRACK
	case "prev":
		vk = keybd_event.VK_MEDIA_PREV_TRACK
	case "vol_up":
		vk = keybd_event.VK_VOLUME_UP
	case "vol_down":
		vk = keybd_event.VK_VOLUME_DOWN
	case "mute":
		vk = keybd_event.VK_VOLUME_MUTE
	}

	kb.SetKeys(vk)
	return kb.Launching()
}
