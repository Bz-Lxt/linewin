package linewin_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/linewin"
)

func TestWindowListingsStayIndependent(t *testing.T) {
	w, err := linewin.New(250)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			w.Append(fmt.Sprintf("L%d", i))
		}(i)
	}
	close(start)
	wg.Wait()
	if w.Len() != n {
		t.Fatalf("Len=%d want %d", w.Len(), n)
	}
	first := w.Window()
	second := w.Window()
	if len(first) < 1 || len(second) < 1 {
		t.Fatalf("empty listings first=%d second=%d", len(first), len(second))
	}
	first[0] = "mutated"
	if second[0] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
