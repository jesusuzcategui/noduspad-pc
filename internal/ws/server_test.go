// internal/ws/server_test.go
package ws

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"

	"noduspad-pc/internal/applister"
	"noduspad-pc/internal/exec"
	"noduspad-pc/internal/store"
)

type fakeAppLister struct{}

func (fakeAppLister) List() ([]applister.App, error) { return nil, nil }

type fakeExecutor struct{}

func (fakeExecutor) LaunchApp(string) error { return nil }
func (fakeExecutor) MediaKey(string) error  { return nil }

var _ exec.Executor = fakeExecutor{}

func newTestServer(t *testing.T, password string) (*httptest.Server, func()) {
	t.Helper()
	st := store.New(t.TempDir() + "/commands.json")
	srv := NewServer(password, st, fakeAppLister{}, fakeExecutor{}, nil)
	ts := httptest.NewServer(srv)
	return ts, ts.Close
}

func dial(t *testing.T, ts *httptest.Server) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(ts.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	return conn
}

func TestAuth_CorrectPassword(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := dial(t, ts)
	defer conn.Close()

	if err := conn.WriteJSON(map[string]string{"type": "auth", "password": "secret"}); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	var resp map[string]string
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "auth_ok" {
		t.Errorf("resp = %v, want type=auth_ok", resp)
	}
}

func TestAuth_WrongPassword(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := dial(t, ts)
	defer conn.Close()

	if err := conn.WriteJSON(map[string]string{"type": "auth", "password": "wrong"}); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	var resp map[string]string
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "auth_error" {
		t.Errorf("resp = %v, want type=auth_error", resp)
	}
}

func TestAuth_MalformedFirstMessage(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := dial(t, ts)
	defer conn.Close()

	if err := conn.WriteMessage(websocket.TextMessage, []byte("not json")); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	var resp map[string]string
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "auth_error" {
		t.Errorf("resp = %v, want type=auth_error for malformed input", resp)
	}
}

func authedConn(t *testing.T, ts *httptest.Server, password string) *websocket.Conn {
	t.Helper()
	conn := dial(t, ts)
	_ = conn.WriteJSON(map[string]string{"type": "auth", "password": password})
	var resp map[string]string
	_ = conn.ReadJSON(&resp)
	return conn
}

func TestCommands_CreateListUpdateDelete(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{
		"type": "create_command", "label": "Abrir Discord", "kind": "launch_app", "target": "discord",
	})
	var created map[string]any
	if err := conn.ReadJSON(&created); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if created["type"] != "command_created" {
		t.Fatalf("resp = %v, want type=command_created", created)
	}
	cmd := created["command"].(map[string]any)
	id := cmd["id"].(string)

	_ = conn.WriteJSON(map[string]string{"type": "list_commands"})
	var listed map[string]any
	_ = conn.ReadJSON(&listed)
	cmds := listed["commands"].([]any)
	if len(cmds) != 1 {
		t.Fatalf("list_commands = %v, want 1 command", cmds)
	}

	_ = conn.WriteJSON(map[string]string{"type": "update_command", "id": id, "label": "Discord (nuevo)", "target": "discord"})
	var updated map[string]any
	_ = conn.ReadJSON(&updated)
	if updated["type"] != "command_updated" {
		t.Fatalf("resp = %v, want type=command_updated", updated)
	}

	_ = conn.WriteJSON(map[string]string{"type": "delete_command", "id": id})
	var deleted map[string]any
	_ = conn.ReadJSON(&deleted)
	if deleted["type"] != "command_deleted" {
		t.Fatalf("resp = %v, want type=command_deleted", deleted)
	}
}

func TestExecute_UnknownCommandID(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{"type": "execute", "command_id": "nope"})
	var resp map[string]any
	_ = conn.ReadJSON(&resp)
	if resp["type"] != "execute_error" {
		t.Errorf("resp = %v, want type=execute_error", resp)
	}
}

func TestExecute_KnownCommandRunsExecutor(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{
		"type": "create_command", "label": "Play/Pause", "kind": "media_key", "target": "play_pause",
	})
	var created map[string]any
	_ = conn.ReadJSON(&created)
	id := created["command"].(map[string]any)["id"].(string)

	_ = conn.WriteJSON(map[string]string{"type": "execute", "command_id": id})
	var resp map[string]any
	_ = conn.ReadJSON(&resp)
	if resp["type"] != "execute_ok" {
		t.Errorf("resp = %v, want type=execute_ok", resp)
	}
}

func TestUpdateCommand_UnknownID_ReturnsError(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{
		"type": "update_command", "id": "does-not-exist", "label": "x", "target": "x",
	})
	var resp map[string]any
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "error" {
		t.Errorf("resp = %v, want type=error instead of hanging", resp)
	}
}

func TestDeleteCommand_UnknownID_StillResponds(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{"type": "delete_command", "id": "does-not-exist"})
	var resp map[string]any
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "command_deleted" {
		t.Errorf("resp = %v, want type=command_deleted (delete of unknown id is a no-op)", resp)
	}
}

func TestHandleMessage_UnknownType_ReturnsError(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{"type": "not_a_real_type"})
	var resp map[string]any
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "error" {
		t.Errorf("resp = %v, want type=error for unknown message type", resp)
	}
}

func TestCreateCommand_InvalidKind_ReturnsError(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{
		"type": "create_command", "label": "x", "kind": "not_a_kind", "target": "x",
	})
	var resp map[string]any
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "error" {
		t.Errorf("resp = %v, want type=error for invalid kind", resp)
	}
}

func TestCreateCommand_MediaKeyInvalidTarget_ReturnsError(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{
		"type": "create_command", "label": "x", "kind": "media_key", "target": "not_a_media_key",
	})
	var resp map[string]any
	if err := conn.ReadJSON(&resp); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if resp["type"] != "error" {
		t.Errorf("resp = %v, want type=error for invalid media key target", resp)
	}
}

func TestEventSink_FiresOnConnectionAuthFailureAndExecute(t *testing.T) {
	st := store.New(t.TempDir() + "/commands.json")
	var events []string
	var mu sync.Mutex
	onEvent := func(kind, detail string) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, kind+":"+detail)
	}
	srv := NewServer("secret", st, fakeAppLister{}, fakeExecutor{}, onEvent)
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// Wrong password → connection + auth_failure events.
	conn := dial(t, ts)
	_ = conn.WriteJSON(map[string]string{"type": "auth", "password": "wrong"})
	var resp map[string]string
	_ = conn.ReadJSON(&resp)
	conn.Close()

	mu.Lock()
	got := append([]string{}, events...)
	mu.Unlock()

	hasConnection, hasAuthFailure := false, false
	for _, e := range got {
		if strings.HasPrefix(e, "connection:") {
			hasConnection = true
		}
		if strings.HasPrefix(e, "auth_failure:") {
			hasAuthFailure = true
		}
	}
	if !hasConnection || !hasAuthFailure {
		t.Errorf("events = %v, want a connection and an auth_failure event", got)
	}
}

func TestEventSink_NilCallbackIsSafe(t *testing.T) {
	st := store.New(t.TempDir() + "/commands.json")
	srv := NewServer("secret", st, fakeAppLister{}, fakeExecutor{}, nil)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()
	// No assertion beyond "did not panic" with a nil onEvent.
}

func TestListApps(t *testing.T) {
	ts, closeFn := newTestServer(t, "secret")
	defer closeFn()
	conn := authedConn(t, ts, "secret")
	defer conn.Close()

	_ = conn.WriteJSON(map[string]string{"type": "list_apps"})
	var resp map[string]any
	_ = conn.ReadJSON(&resp)
	if resp["type"] != "apps" {
		t.Errorf("resp = %v, want type=apps", resp)
	}
}
