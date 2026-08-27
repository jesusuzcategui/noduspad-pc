package exec

import "testing"

func TestValidMediaKey(t *testing.T) {
	valid := []string{"play_pause", "next", "prev", "vol_up", "vol_down", "mute"}
	for _, key := range valid {
		if !ValidMediaKey(key) {
			t.Errorf("ValidMediaKey(%q) = false, want true", key)
		}
	}
	if ValidMediaKey("not_a_key") {
		t.Error("ValidMediaKey(\"not_a_key\") = true, want false")
	}
}
