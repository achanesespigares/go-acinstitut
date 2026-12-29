package main

import (
	"fmt"
	"strings"
	"sync"
)

// section 6, with the race detector
func main() {
	tickets := []string{"bravas", "broth", "flan"}
	ready := make([]string, len(tickets))
	var wg sync.WaitGroup
	for i, c := range tickets {
		wg.Go(func() {
			ready[i] = strings.ToUpper(c)
		})
	}
	wg.Wait()
	fmt.Println(ready)
}
