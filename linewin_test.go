package linewin

import (
	"errors"
	"sync"
	"testing"
)

func TestNewInvalidLimit(t *testing.T) {
	_, err := New(0)
	if !errors.Is(err, ErrInvalidLimit) {
		t.Fatalf("want ErrInvalidLimit, got %v", err)
	}
}

func TestAppendDropsOldest(t *testing.T) {
	w, err := New(2)
	if err != nil {
		t.Fatal(err)
	}
	w.Append("a")
	w.Append("b")
	w.Append("c")
	got := w.Lines()
	if len(got) != 2 || got[0] != "b" || got[1] != "c" {
		t.Fatalf("want [b c], got %v", got)
	}
	if w.Len() != 2 {
		t.Fatalf("len=%d", w.Len())
	}
}

func TestAppendEmptyString(t *testing.T) {
	w, err := New(2)
	if err != nil {
		t.Fatal(err)
	}
	w.Append("")
	got := w.Lines()
	if len(got) != 1 || got[0] != "" {
		t.Fatalf("got %v", got)
	}
}

func TestLinesCopy(t *testing.T) {
	w, err := New(2)
	if err != nil {
		t.Fatal(err)
	}
	w.Append("a")
	w.Append("b")
	got := w.Lines()
	got[0] = "zzz"
	again := w.Lines()
	if again[0] != "a" {
		t.Fatalf("internal mutated, got %v", again)
	}
}

func TestClear(t *testing.T) {
	w, err := New(2)
	if err != nil {
		t.Fatal(err)
	}
	w.Append("a")
	w.Clear()
	if w.Len() != 0 {
		t.Fatalf("len=%d", w.Len())
	}
	w.Append("x")
	got := w.Lines()
	if len(got) != 1 || got[0] != "x" {
		t.Fatalf("got %v", got)
	}
}

func TestConcurrentAppend(t *testing.T) {
	w, err := New(100)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w.Append("x")
		}()
	}
	wg.Wait()
	if w.Len() != 50 {
		t.Fatalf("len=%d", w.Len())
	}
}
