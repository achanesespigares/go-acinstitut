package main

// exercise 1: Luis arrives after 3 seconds; it works, but the race is still there

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	left := 1
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		if left > 0 {
			time.Sleep(2 * time.Second)
			left--
			fmt.Println(waiter, "sells croquetas")
		}
	}
	wg.Add(2)
	go sell("Ana", 0)
	go sell("Luis", 3)
	wg.Wait()
	fmt.Println("left:", left)
}
