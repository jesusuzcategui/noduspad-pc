package store

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "commands.json")
	return New(path)
}

func TestStore_ListEmptyWhenFileMissing(t *testing.T) {
	s := newTestStore(t)
	cmds, err := s.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(cmds) != 0 {
		t.Errorf("List() = %v, want empty", cmds)
	}
}

func TestStore_CreateThenList(t *testing.T) {
	s := newTestStore(t)
	created, err := s.Create("Abrir Discord", KindLaunchApp, "/usr/bin/discord")
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.ID == "" {
		t.Error("Create should assign a non-empty ID")
	}

	cmds, err := s.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(cmds) != 1 || cmds[0].Label != "Abrir Discord" {
		t.Errorf("List() = %v, want one command labeled 'Abrir Discord'", cmds)
	}
}

func TestStore_Persists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.json")
	s1 := New(path)
	if _, err := s1.Create("Play/Pause", KindMediaKey, "play_pause"); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	s2 := New(path)
	cmds, err := s2.List()
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(cmds) != 1 {
		t.Fatalf("List() after reload = %v, want one command", cmds)
	}
}

func TestStore_UpdateAndDelete(t *testing.T) {
	s := newTestStore(t)
	created, _ := s.Create("Old label", KindLaunchApp, "old-target")

	updated, err := s.Update(created.ID, "New label", "new-target")
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated.Label != "New label" || updated.Target != "new-target" {
		t.Errorf("Update() = %+v, want label/target updated", updated)
	}

	if err := s.Delete(created.ID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
	cmds, _ := s.List()
	if len(cmds) != 0 {
		t.Errorf("List() after Delete = %v, want empty", cmds)
	}
}

func TestStore_UpdateUnknownID(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Update("does-not-exist", "x", "y"); err == nil {
		t.Fatal("expected error updating an unknown command ID")
	}
}

func TestStore_ListCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "commands.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatalf("failed to write fixture: %v", err)
	}
	s := New(path)
	cmds, err := s.List()
	if err != nil {
		t.Fatalf("List should not error on a corrupt file, got: %v", err)
	}
	if len(cmds) != 0 {
		t.Errorf("List() on corrupt file = %v, want empty", cmds)
	}
}
