// internal/ws/server.go
package ws

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/store"
)

var errUnknownKind = errors.New("unknown command kind")

// maxMessageSize bounds a single inbound WS frame. This protocol's messages
// (auth, CRUD payloads, execute) are all tiny JSON objects; 64KB is
// generous headroom while still protecting the process from an
// unauthenticated peer streaming an oversized frame before auth is even
// evaluated.
const maxMessageSize = 64 << 10

// authReadTimeout bounds how long an upgraded-but-unauthenticated
// connection can sit without sending its auth message, so a peer that
// completes the WS upgrade and then sends nothing doesn't pin a goroutine
// forever. This server listens on the LAN, not just localhost.
const authReadTimeout = 10 * time.Second

// messageReadTimeout bounds how long an authenticated connection can go
// without sending any message. Kept longer than authReadTimeout since a
// legitimate client may sit idle between button presses.
const messageReadTimeout = 60 * time.Second

type Server struct {
	password string
	store    *store.Store
	apps     applister.AppLister
	exec     exec.Executor
	upgrader websocket.Upgrader
	onEvent  func(kind, detail string)

	// connsMu guards conns, the set of currently-upgraded WebSocket
	// connections. http.Server.Shutdown does not close hijacked
	// connections (gorilla/websocket's Upgrade hijacks the underlying TCP
	// conn), so a plain Shutdown call leaves any live WebSocket client
	// connected and able to keep executing commands against a server the
	// GUI believes is stopped. CloseAll lets callers (the GUI's stop())
	// force those connections closed alongside Shutdown.
	connsMu sync.Mutex
	conns   map[*websocket.Conn]struct{}
}

func NewServer(password string, st *store.Store, apps applister.AppLister, ex exec.Executor, onEvent func(kind, detail string)) *Server {
	if onEvent == nil {
		onEvent = func(string, string) {}
	}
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
		onEvent: onEvent,
		conns:   make(map[*websocket.Conn]struct{}),
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	s.trackConn(conn)
	defer s.untrackConn(conn)
	s.onEvent("connection", "client="+r.RemoteAddr)

	if !s.authenticate(conn) {
		return
	}
	s.loop(conn)
}

func (s *Server) trackConn(conn *websocket.Conn) {
	s.connsMu.Lock()
	defer s.connsMu.Unlock()
	s.conns[conn] = struct{}{}
}

func (s *Server) untrackConn(conn *websocket.Conn) {
	s.connsMu.Lock()
	defer s.connsMu.Unlock()
	delete(s.conns, conn)
}

// CloseAll force-closes every currently tracked WebSocket connection. This
// is deliberately minimal — no close handshake, just closing the
// underlying connection so each connection's read loop (in loop/authenticate)
// returns an error and its goroutine exits. Intended to be called alongside
// http.Server.Shutdown, which does not close hijacked connections on its
// own.
func (s *Server) CloseAll() {
	s.connsMu.Lock()
	defer s.connsMu.Unlock()
	for conn := range s.conns {
		_ = conn.Close()
	}
}

func (s *Server) authenticate(conn *websocket.Conn) bool {
	conn.SetReadLimit(maxMessageSize)
	_ = conn.SetReadDeadline(time.Now().Add(authReadTimeout))

	var msg inbound
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "auth" {
		s.onEvent("auth_failure", "malformed auth message")
		_ = conn.WriteJSON(authError{Type: "auth_error", Message: "expected auth message"})
		return false
	}
	if subtle.ConstantTimeCompare([]byte(msg.Password), []byte(s.password)) != 1 {
		s.onEvent("auth_failure", "incorrect password")
		_ = conn.WriteJSON(authError{Type: "auth_error", Message: "incorrect password"})
		return false
	}
	return conn.WriteJSON(authOK{Type: "auth_ok"}) == nil
}

func (s *Server) loop(conn *websocket.Conn) {
	for {
		_ = conn.SetReadDeadline(time.Now().Add(messageReadTimeout))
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
	case "list_apps":
		s.handleListApps(conn)
	case "execute":
		s.handleExecute(conn, msg)
	default:
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: "unknown message type: " + msg.Type})
	}
}

// validateKindAndTarget rejects a create/update request whose Kind isn't
// one of the store's known kinds, or whose Target isn't a valid media key
// when Kind is media_key. This closes off two problems: an unrecognized
// kind being stored and only failing later at execute time, and a
// launch_app command being created with an arbitrary target string that
// linuxExecutor.LaunchApp would later exec directly.
func validateKindAndTarget(kind store.Kind, target string) error {
	switch kind {
	case store.KindLaunchApp:
		return nil
	case store.KindMediaKey:
		if !exec.ValidMediaKey(target) {
			return errors.New("invalid media key target: " + target)
		}
		return nil
	default:
		return errUnknownKind
	}
}

func (s *Server) handleListCommands(conn *websocket.Conn) {
	cmds, err := s.store.List()
	if err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	_ = conn.WriteJSON(commandsMsg{Type: "commands", Commands: toDTOs(cmds)})
}

func (s *Server) handleCreateCommand(conn *websocket.Conn, msg inbound) {
	kind := store.Kind(msg.Kind)
	if err := validateKindAndTarget(kind, msg.Target); err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	cmd, err := s.store.Create(msg.Label, kind, msg.Target)
	if err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	_ = conn.WriteJSON(commandChangedMsg{Type: "command_created", Command: toDTO(cmd)})
}

func (s *Server) handleUpdateCommand(conn *websocket.Conn, msg inbound) {
	existing, found, err := s.store.Get(msg.ID)
	if err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	if !found {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: "command not found: " + msg.ID})
		return
	}
	if err := validateKindAndTarget(existing.Kind, msg.Target); err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	cmd, err := s.store.Update(msg.ID, msg.Label, msg.Target)
	if err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	_ = conn.WriteJSON(commandChangedMsg{Type: "command_updated", Command: toDTO(cmd)})
}

func (s *Server) handleDeleteCommand(conn *websocket.Conn, msg inbound) {
	if err := s.store.Delete(msg.ID); err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	_ = conn.WriteJSON(commandDeletedMsg{Type: "command_deleted", ID: msg.ID})
}

func (s *Server) handleListApps(conn *websocket.Conn) {
	apps, err := s.apps.List()
	if err != nil {
		_ = conn.WriteJSON(errorMsg{Type: "error", Message: err.Error()})
		return
	}
	dtos := make([]appDTO, len(apps))
	for i, a := range apps {
		dtos[i] = appDTO{ID: a.ID, Name: a.Name, Icon: a.Icon}
	}
	_ = conn.WriteJSON(appsMsg{Type: "apps", Apps: dtos})
}

func (s *Server) handleExecute(conn *websocket.Conn, msg inbound) {
	cmd, found, err := s.store.Get(msg.CommandID)
	if err != nil || !found {
		s.onEvent("command_executed", fmt.Sprintf("id=%s result=error message=%q", msg.CommandID, "comando no encontrado"))
		_ = conn.WriteJSON(executeErrorMsg{Type: "execute_error", CommandID: msg.CommandID, Message: "comando no encontrado"})
		return
	}

	var execErr error
	switch cmd.Kind {
	case store.KindLaunchApp:
		execErr = s.exec.LaunchApp(cmd.Target)
	case store.KindMediaKey:
		execErr = s.exec.MediaKey(cmd.Target)
	default:
		execErr = errUnknownKind
	}

	if execErr != nil {
		s.onEvent("command_executed", fmt.Sprintf("id=%s kind=%s target=%s result=error message=%q", cmd.ID, cmd.Kind, cmd.Target, execErr.Error()))
		_ = conn.WriteJSON(executeErrorMsg{Type: "execute_error", CommandID: msg.CommandID, Message: execErr.Error()})
		return
	}
	s.onEvent("command_executed", fmt.Sprintf("id=%s kind=%s target=%s result=ok", cmd.ID, cmd.Kind, cmd.Target))
	_ = conn.WriteJSON(executeOKMsg{Type: "execute_ok", CommandID: msg.CommandID})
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
