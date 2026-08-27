// internal/ws/server.go
package ws

import (
	"crypto/subtle"
	"net/http"

	"github.com/gorilla/websocket"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/store"
)

type Server struct {
	password string
	store    *store.Store
	apps     applister.AppLister
	exec     exec.Executor
	upgrader websocket.Upgrader
}

func NewServer(password string, st *store.Store, apps applister.AppLister, ex exec.Executor) *Server {
	return &Server{
		password: password,
		store:    st,
		apps:     apps,
		exec:     ex,
		upgrader: websocket.Upgrader{
			// Personal LAN tool, single known client — origin checking adds
			// no real protection here and blocks the RN WebView/native client.
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	if !s.authenticate(conn) {
		return
	}
	s.loop(conn)
}

func (s *Server) authenticate(conn *websocket.Conn) bool {
	var msg inbound
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "auth" {
		_ = conn.WriteJSON(authError{Type: "auth_error", Message: "expected auth message"})
		return false
	}
	if subtle.ConstantTimeCompare([]byte(msg.Password), []byte(s.password)) != 1 {
		_ = conn.WriteJSON(authError{Type: "auth_error", Message: "incorrect password"})
		return false
	}
	return conn.WriteJSON(authOK{Type: "auth_ok"}) == nil
}

func (s *Server) loop(conn *websocket.Conn) {
	for {
		var msg inbound
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		s.handleMessage(conn, msg)
	}
}

func (s *Server) handleMessage(conn *websocket.Conn, msg inbound) {
	switch msg.Type {
	case "list_commands":
		s.handleListCommands(conn)
	case "create_command":
		s.handleCreateCommand(conn, msg)
	case "update_command":
		s.handleUpdateCommand(conn, msg)
	case "delete_command":
		s.handleDeleteCommand(conn, msg)
	}
}

func (s *Server) handleListCommands(conn *websocket.Conn) {
	cmds, err := s.store.List()
	if err != nil {
		return
	}
	_ = conn.WriteJSON(commandsMsg{Type: "commands", Commands: toDTOs(cmds)})
}

func (s *Server) handleCreateCommand(conn *websocket.Conn, msg inbound) {
	cmd, err := s.store.Create(msg.Label, store.Kind(msg.Kind), msg.Target)
	if err != nil {
		return
	}
	_ = conn.WriteJSON(commandChangedMsg{Type: "command_created", Command: toDTO(cmd)})
}

func (s *Server) handleUpdateCommand(conn *websocket.Conn, msg inbound) {
	cmd, err := s.store.Update(msg.ID, msg.Label, msg.Target)
	if err != nil {
		return
	}
	_ = conn.WriteJSON(commandChangedMsg{Type: "command_updated", Command: toDTO(cmd)})
}

func (s *Server) handleDeleteCommand(conn *websocket.Conn, msg inbound) {
	if err := s.store.Delete(msg.ID); err != nil {
		return
	}
	_ = conn.WriteJSON(commandDeletedMsg{Type: "command_deleted", ID: msg.ID})
}

func toDTO(c store.Command) commandDTO {
	return commandDTO{ID: c.ID, Label: c.Label, Kind: string(c.Kind), Target: c.Target}
}

func toDTOs(cmds []store.Command) []commandDTO {
	out := make([]commandDTO, len(cmds))
	for i, c := range cmds {
		out[i] = toDTO(c)
	}
	return out
}
