package linewin_test

import (
	"sync"
	"testing"

	"github.com/Bz-Lxt/linewin"
)

func TestOpsMatchesCompletedAppends(t *testing.T) {
	w, err := linewin.New(250)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			w.Append("x")
		}()
	}
	close(start)
	wg.Wait()
	if w.Len() != n {
		t.Fatalf("Len=%d want %d", w.Len(), n)
	}
	if w.Ops() != n {
		t.Fatalf("Ops=%d want %d", w.Ops(), n)
	}
}
