package applog

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Event struct {
	Time   time.Time
	Kind   string
	Detail string
}

type Logger struct {
	mu     sync.Mutex
	file   *os.File
	closed bool
}

func New(path string) (*Logger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	return &Logger{file: f}, nil
}

// Log appends one line for e. A write failure (disk full, permissions
// changed after New) is a silent no-op — the event log is a convenience,
// not load-bearing for the server's actual function, per the design spec.
func (l *Logger) Log(e Event) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	line := fmt.Sprintf("%s %s %s\n", e.Time.Format(time.RFC3339), e.Kind, e.Detail)
	_, _ = l.file.WriteString(line)
}

func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return nil
	}
	l.closed = true
	return l.file.Close()
}
