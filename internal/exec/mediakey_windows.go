//go:build windows

package exec

import "github.com/micmonay/keybd_event"

// pressMediaKey sends the OS-level virtual key press for key. key is
// guaranteed valid by the caller (ValidMediaKey checked first).
//
// Mirrors mediakey_linux.go — the keybd_event library exposes the same
// cross-platform API (NewKeyBonding/SetKeys/Launching) on Windows. Not
// verified on an actual Windows host: added because exec_windows.go's
// MediaKey calls pressMediaKey, and only a linux-tagged implementation
// existed before this file.
func pressMediaKey(key string) error {
	kb, err := keybd_event.NewKeyBonding()
	if err != nil {
		return err
	}

	var vk int
	switch key {
	case "play_pause":
		vk = keybd_event.VK_PLAYPAUSE
	case "next":
		vk = keybd_event.VK_NEXTSONG
	case "prev":
		vk = keybd_event.VK_PREVIOUSSONG
	case "vol_up":
		vk = keybd_event.VK_VOLUMEUP
	case "vol_down":
		vk = keybd_event.VK_VOLUMEDOWN
	case "mute":
		vk = keybd_event.VK_MUTE
	}

	kb.SetKeys(vk)
	return kb.Launching()
}
