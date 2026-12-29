package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// a single cancel tells a thousand goroutines at once
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	var ready, told atomic.Int64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			ready.Add(1)
			<-ctx.Done()
			told.Add(1)
		})
	}
	for ready.Load() < 1000 {
	}
	cancel()
	wg.Wait()
	fmt.Println("told:", told.Load())
}
