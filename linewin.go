package linewin

import (
	"errors"
	"sync"
	"sync/atomic"
)

var ErrInvalidLimit = errors.New("linewin: invalid limit")

// Win keeps the most recent lines up to a fixed limit.
type Win struct {
	mu    sync.Mutex
	limit int
	lines []string
	ops   int64
}

func New(limit int) (*Win, error) {
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}
	return &Win{limit: limit, lines: make([]string, 0, limit)}, nil
}

func (w *Win) Append(line string) {
	w.mu.Lock()
	w.lines = append(w.lines, line)
	if len(w.lines) > w.limit {
		n := len(w.lines) - w.limit
		kept := make([]string, w.limit)
		copy(kept, w.lines[n:])
		w.lines = kept
	}
	w.mu.Unlock()
	atomic.AddInt64(&w.ops, 1)
}

// Ops returns how many Append calls have finished.
func (w *Win) Ops() int {
	return int(atomic.LoadInt64(&w.ops))
}

func (w *Win) Lines() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]string, len(w.lines))
	copy(out, w.lines)
	return out
}

func (w *Win) Len() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	return len(w.lines)
}

func (w *Win) Clear() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lines = w.lines[:0]
}
