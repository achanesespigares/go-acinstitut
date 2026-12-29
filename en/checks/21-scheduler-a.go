package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	// how much a goroutine takes up: 100,000 waiting on a channel
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	wait := make(chan struct{})
	var wg sync.WaitGroup
	for range 100_000 {
		wg.Go(func() { <-wait })
	}
	runtime.ReadMemStats(&after)
	each := float64(after.StackInuse-before.StackInuse) / 100_000
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
	fmt.Println("stack of each one, between 2 and 3 KB:", each >= 2048 && each < 3072)
	close(wait)
	wg.Wait()

	// exercise 3: with a single burner, 1000 goroutines that sleep for 1 s (here, 100 ms)
	runtime.GOMAXPROCS(1)
	u := 100 * time.Millisecond
	t := time.Now()
	for range 1000 {
		wg.Go(func() { time.Sleep(u) })
	}
	fmt.Println("with 1000 inside at once:", runtime.NumGoroutine())
	wg.Wait()
	fmt.Println("1000 waits of one unit last:", int64(time.Since(t).Round(u)/u), "unit")
}
