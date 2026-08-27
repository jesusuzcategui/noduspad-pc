package exec

import (
	"fmt"
	"sync"
	"time"

	"github.com/micmonay/keybd_event"
)

// NOTE: the constant names documented in the plan (VK_MEDIA_PLAY_PAUSE,
// VK_MEDIA_NEXT_TRACK, VK_MEDIA_PREV_TRACK) do not exist in
// github.com/micmonay/keybd_event v1.1.2. Verified via `go doc -all
// github.com/micmonay/keybd_event`; the real exported names are
// VK_PLAYPAUSE, VK_NEXTSONG, VK_PREVIOUSSONG, VK_VOLUMEUP, VK_VOLUMEDOWN,
// and VK_MUTE.

var (
	kbOnce sync.Once
	kb     keybd_event.KeyBonding
	kbErr  error
	// kbMu guards the SetKeys+Launching pair below. Reusing a single
	// KeyBonding across presses (see getKeyBonding's doc comment) is only
	// safe if callers serialize on it: two WS connections each run in their
	// own goroutine, so concurrent pressMediaKey calls could otherwise race
	// one goroutine's SetKeys against another's Launching on the same
	// shared kb.
	kbMu sync.Mutex
)

// getKeyBonding lazily creates the process-wide keybd_event key bonding
// exactly once, via sync.Once. The vendored library's README (and its own
// example) call out that on Linux it is "very important" to wait 2 seconds
// after NewKeyBonding() before the first key press, or the event is
// silently dropped by the not-yet-registered uinput device. Doing this once
// (instead of on every pressMediaKey call) means only the very first call
// in the process pays that 2s cost, and every call after it reuses the same
// binding — KeyBonding holds no OS handle itself (the uinput fd is a
// package-level var in the vendored library, guarded by its own idempotent
// initKeyBD() check), and SetKeys/AddKey/Clear all take pointer receivers
// and overwrite the previous key selection, so reusing the same instance
// across presses is safe *as long as callers serialize on kbMu* — see
// pressMediaKey, which holds kbMu for its SetKeys+Launching pair. Without
// that lock, two WS connections (each running in its own goroutine) could
// race one goroutine's SetKeys against another's Launching on this shared
// kb.
func getKeyBonding() (*keybd_event.KeyBonding, error) {
	kbOnce.Do(func() {
		kb, kbErr = keybd_event.NewKeyBonding()
		if kbErr != nil {
			kbErr = fmt.Errorf("initializing media key device (uinput): %w (see README's Linux setup section)", kbErr)
			return
		}
		time.Sleep(2 * time.Second)
	})
	return &kb, kbErr
}

// InitMediaKeys eagerly triggers the one-time key bonding initialization
// (including the mandatory ~2s uinput warm-up), so a missing/unreadable
// /dev/uinput is discovered and reported at process startup instead of
// surfacing as a silently dropped first press mid-session.
func InitMediaKeys() error {
	_, err := getKeyBonding()
	return err
}

// pressMediaKey sends the OS-level virtual key press for key. key is
// guaranteed valid by the caller (ValidMediaKey checked first).
func pressMediaKey(key string) error {
	kbPtr, err := getKeyBonding()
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

	kbMu.Lock()
	defer kbMu.Unlock()
	kbPtr.SetKeys(vk)
	return kbPtr.Launching()
}
