package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// un solo cancel avisa a mil goroutines a la vez
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	var listas, avisadas atomic.Int64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			listas.Add(1)
			<-ctx.Done()
			avisadas.Add(1)
		})
	}
	for listas.Load() < 1000 {
	}
	cancel()
	wg.Wait()
	fmt.Println("avisadas:", avisadas.Load())
}
