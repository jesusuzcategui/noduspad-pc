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
	// Task 5/6 add cases here (list_commands, create_command, update_command,
	// delete_command, list_apps, execute). Unknown types are ignored for now.
}
