// internal/ws/server_test.go
package ws

import (
	"net/http/httptest"
	"strings"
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
	srv := NewServer(password, st, fakeAppLister{}, fakeExecutor{})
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
