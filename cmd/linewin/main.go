package main

import (
	"fmt"
	"os"

	"github.com/Bz-Lxt/linewin"
)

func main() {
	limit := 8
	if n := len(os.Args) - 1; n > limit {
		limit = n
	}
	if limit < 1 {
		limit = 1
	}
	w, err := linewin.New(limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, line := range os.Args[1:] {
		w.Append(line)
	}
	fmt.Println(w.Lines())
}
