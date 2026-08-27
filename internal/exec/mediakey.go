package exec

import "github.com/micmonay/keybd_event"

// pressMediaKey sends the OS-level virtual key press for key. key is
// guaranteed valid by the caller (ValidMediaKey checked first).
//
// NOTE: the constant names documented in the plan (VK_MEDIA_PLAY_PAUSE,
// VK_MEDIA_NEXT_TRACK, VK_MEDIA_PREV_TRACK) do not exist in
// github.com/micmonay/keybd_event v1.1.2. Verified via `go doc -all
// github.com/micmonay/keybd_event`; the real exported names are
// VK_PLAYPAUSE, VK_NEXTSONG, VK_PREVIOUSSONG, VK_VOLUMEUP, VK_VOLUMEDOWN,
// and VK_MUTE.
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
