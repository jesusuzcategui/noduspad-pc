package exec

// Executor runs a resolved command on the host machine.
type Executor interface {
	LaunchApp(target string) error
	MediaKey(key string) error
}

var validMediaKeys = map[string]bool{
	"play_pause": true,
	"next":       true,
	"prev":       true,
	"vol_up":     true,
	"vol_down":   true,
	"mute":       true,
}

// ValidMediaKey reports whether key is one of the fixed media_key targets
// the protocol supports. Kept pure/testable separately from the OS-level
// key-press call, which needs real hardware to verify end to end.
func ValidMediaKey(key string) bool {
	return validMediaKeys[key]
}
