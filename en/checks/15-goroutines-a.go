package main

import (
	"fmt"
	"sync"
	"time"
)

// Without printing: the vegetables and the salad finish at the same time, and their order isn't guaranteed.
func cook(dish string, seconds int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(seconds) * time.Second)
}

func cook2(dish string, seconds int) {
	time.Sleep(time.Duration(seconds) * time.Second)
	fmt.Println("ready:", dish)
}

func main() {
	// section 3 and exercise 1: with the salad, 4 in total, and it takes 3 seconds
	t := time.Now()
	var wg sync.WaitGroup
	wg.Add(4)
	go cook("broth", 3, &wg)
	go cook("vegetables", 1, &wg)
	go cook("bread", 2, &wg)
	go cook("salad", 1, &wg)
	wg.Wait()
	fmt.Println("it takes", time.Since(t).Round(time.Second))
	// exercise 4
	t = time.Now()
	var wg2 sync.WaitGroup
	wg2.Go(func() { cook2("broth", 3) })
	wg2.Go(func() { cook2("vegetables", 1) })
	wg2.Go(func() { cook2("bread", 2) })
	wg2.Wait()
	fmt.Println("it takes", time.Since(t).Round(time.Second))
	// exercise 5
	t = time.Now()
	var wg3 sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg3.Go(func() { time.Sleep(time.Duration(i) * time.Second) })
	}
	wg3.Wait()
	fmt.Println("it takes", time.Since(t).Round(time.Second))
}
