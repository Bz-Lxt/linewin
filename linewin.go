package linewin

import (
	"errors"
	"runtime"
	"sync"
)

var ErrInvalidLimit = errors.New("linewin: invalid limit")

// Win keeps the most recent lines up to a fixed limit.
type Win struct {
	mu      sync.Mutex
	limit   int
	lines   []string
	scratch []string
}

func New(limit int) (*Win, error) {
	if limit <= 0 {
		return nil, ErrInvalidLimit
	}
	return &Win{limit: limit, lines: make([]string, 0, limit)}, nil
}

func (w *Win) Append(line string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.lines = append(w.lines, line)
	if len(w.lines) > w.limit {
		n := len(w.lines) - w.limit
		kept := make([]string, w.limit)
		copy(kept, w.lines[n:])
		w.lines = kept
	}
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

func (w *Win) Window() []string {
	w.mu.Lock()
	n := len(w.lines)
	if cap(w.scratch) < n {
		w.scratch = make([]string, n)
	} else {
		w.scratch = w.scratch[:n]
	}
	copy(w.scratch, w.lines)
	w.mu.Unlock()
	runtime.Gosched()
	return w.scratch
}
