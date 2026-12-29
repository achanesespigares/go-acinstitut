package main

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"time"
)

func dispense(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := 1; ; n++ {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func bring(vegetables ...string) <-chan string {
	out := make(chan string)
	go func() {
		for _, v := range vegetables {
			out <- v
		}
		close(out)
	}()
	return out
}

func peel(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		for v := range in {
			peeled := v + " peeled"
			out <- peeled
		}
		close(out)
	}()
	return out
}

func chop(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		for v := range in {
			chopped := v + " and chopped"
			out <- chopped
		}
		close(out)
	}()
	return out
}

func merge(inputs ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, e := range inputs {
		wg.Go(func() {
			for p := range e {
				out <- p
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	// exercise 5: without cancel
	ctx, cancel := context.WithCancel(context.Background())
	numbers := dispense(ctx)
	for range 3 {
		n := <-numbers
		fmt.Println("number", n)
	}
	_ = cancel
	time.Sleep(time.Second)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())

	// exercise 7: two peelers; the order isn't guaranteed, so it's sorted
	var results []string
	vegetables := bring("potato", "carrot")
	for v := range chop(merge(peel(vegetables), peel(vegetables))) {
		results = append(results, v)
	}
	slices.Sort(results)
	fmt.Println(len(results), results)
}
