package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func cook(ctx context.Context, dish string, seconds int, wg *sync.WaitGroup) {
	defer wg.Done()
	select {
	case <-time.After(time.Duration(seconds) * time.Second):
		fmt.Println("ready:", dish)
	case <-ctx.Done():
		fmt.Println("canceled:", dish)
	}
}

// exercise 2
func cookRight(ctx context.Context, dish string, seconds int, window chan string) {
	select {
	case <-time.After(time.Duration(seconds) * time.Second):
	case <-ctx.Done():
		return
	}
	select {
	case window <- dish:
	case <-ctx.Done():
	}
}

func main() {
	// exercise 1: the deadline, at 5 seconds
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	var wg sync.WaitGroup
	wg.Add(3)
	go cook(ctx, "broth", 1, &wg)
	go cook(ctx, "stew", 4, &wg)
	go cook(ctx, "bread", 2, &wg)
	wg.Wait()
	cancel()

	// exercise 2
	ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
	hot := make(chan string)
	go cookRight(ctx, "broth", 5, hot)
	select {
	case p := <-hot:
		fmt.Println("serving", p)
	case <-ctx.Done():
		fmt.Println("the broth is taking too long: I'll serve bread")
	}
	time.Sleep(4 * time.Second)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
	cancel()

	// exercise 3
	ctx, cancel = context.WithCancel(context.Background())
	fmt.Println(ctx.Err())
	cancel()
	cancel()
	fmt.Println(ctx.Err())

	// exercise 5
	dishes := make(chan string)
	go func() {
		for {
			time.Sleep(time.Second)
			dishes <- "dish"
		}
	}()
	ctx, cancel = context.WithTimeout(context.Background(), 3500*time.Millisecond)
	n := 0
count:
	for {
		select {
		case <-dishes:
			n++
		case <-ctx.Done():
			fmt.Println(n)
			break count
		}
	}
	cancel()

	// exercise 6
	service, closeUp := context.WithCancel(context.Background())
	table4, leave := context.WithTimeout(service, time.Second)
	time.AfterFunc(3*time.Second, closeUp)
	time.Sleep(2 * time.Second)
	fmt.Println(service.Err(), table4.Err())
	leave()

	// exercise 7: the parent at 2 seconds, the child at 5
	parent, c1 := context.WithTimeout(context.Background(), 2*time.Second)
	child, c2 := context.WithTimeout(parent, 5*time.Second)
	t := time.Now()
	<-child.Done()
	fmt.Println(time.Since(t).Round(time.Second), child.Err())
	c2()
	c1()

	// exercise 8
	ctx, cancel = context.WithCancel(context.Background())
	context.AfterFunc(ctx, func() {
		fmt.Println("clear table 4")
	})
	fmt.Println("table 4 asks for the bill")
	cancel()
	time.Sleep(time.Second)
}
