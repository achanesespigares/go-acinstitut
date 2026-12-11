package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var servidas atomic.Int64
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			servidas.Add(1)
		})
	}
	wg.Wait()
	fmt.Println("servidas:", servidas.Load())
}
