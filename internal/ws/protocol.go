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

type commandDTO struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Kind   string `json:"kind"`
	Target string `json:"target"`
}

type commandsMsg struct {
	Type     string       `json:"type"`
	Commands []commandDTO `json:"commands"`
}

type commandChangedMsg struct {
	Type    string     `json:"type"`
	Command commandDTO `json:"command"`
}

type commandDeletedMsg struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type appDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon,omitempty"`
}

type appsMsg struct {
	Type string   `json:"type"`
	Apps []appDTO `json:"apps"`
}

type executeOKMsg struct {
	Type      string `json:"type"`
	CommandID string `json:"command_id"`
}

type executeErrorMsg struct {
	Type      string `json:"type"`
	CommandID string `json:"command_id"`
	Message   string `json:"message"`
}

// errorMsg is a generic outbound error for message types/handlers that
// don't have a more specific error shape (unlike executeErrorMsg, which
// carries a command_id). Used so a failure never leaves the client waiting
// forever for a response that will never arrive.
type errorMsg struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}
