// internal/ws/protocol.go
package ws

// inbound is a flat envelope covering every client → server message shape.
// Fields are optional per message type; the small overlap is simpler than a
// discriminated-union type per message for a protocol this size.
type inbound struct {
	Type      string `json:"type"`
	Password  string `json:"password,omitempty"`
	Label     string `json:"label,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Target    string `json:"target,omitempty"`
	ID        string `json:"id,omitempty"`
	CommandID string `json:"command_id,omitempty"`
}

type authOK struct {
	Type string `json:"type"`
}

type authError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
