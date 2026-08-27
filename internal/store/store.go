package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Kind string

const (
	KindLaunchApp Kind = "launch_app"
	KindMediaKey  Kind = "media_key"
)

type Command struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Kind   Kind   `json:"kind"`
	Target string `json:"target"`
}

type Store struct {
	mu   sync.Mutex
	path string
}

func New(path string) *Store {
	return &Store{path: path}
}

func (s *Store) List() ([]Command, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readLocked()
}

func (s *Store) Get(id string) (Command, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cmds, err := s.readLocked()
	if err != nil {
		return Command{}, false, err
	}
	for _, c := range cmds {
		if c.ID == id {
			return c, true, nil
		}
	}
	return Command{}, false, nil
}

func (s *Store) Create(label string, kind Kind, target string) (Command, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cmds, err := s.readLocked()
	if err != nil {
		return Command{}, err
	}
	cmd := Command{ID: newID(), Label: label, Kind: kind, Target: target}
	cmds = append(cmds, cmd)
	if err := s.writeLocked(cmds); err != nil {
		return Command{}, err
	}
	return cmd, nil
}

func (s *Store) Update(id, label, target string) (Command, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cmds, err := s.readLocked()
	if err != nil {
		return Command{}, err
	}
	for i, c := range cmds {
		if c.ID == id {
			cmds[i].Label = label
			cmds[i].Target = target
			if err := s.writeLocked(cmds); err != nil {
				return Command{}, err
			}
			return cmds[i], nil
		}
	}
	return Command{}, errors.New("command not found: " + id)
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cmds, err := s.readLocked()
	if err != nil {
		return err
	}
	out := cmds[:0]
	for _, c := range cmds {
		if c.ID != id {
			out = append(out, c)
		}
	}
	return s.writeLocked(out)
}

func (s *Store) readLocked() ([]Command, error) {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return []Command{}, nil
	}
	if err != nil {
		return nil, err
	}
	var cmds []Command
	if err := json.Unmarshal(data, &cmds); err != nil {
		// Corrupt file: don't crash the server, start fresh in memory.
		return []Command{}, nil
	}
	return cmds, nil
}

func (s *Store) writeLocked(cmds []Command) error {
	if cmds == nil {
		cmds = []Command{}
	}
	data, err := json.MarshalIndent(cmds, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dirOf(s.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

func newID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func dirOf(path string) string {
	return filepath.Dir(path)
}
