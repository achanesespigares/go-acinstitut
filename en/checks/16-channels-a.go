package main

import "fmt"

// exercise 1
func double(n int, r chan int) {
	r <- 2 * n
}

// exercise 8
func peel(in <-chan string, out chan<- string) {
	for v := range in {
		out <- "peeled: " + v
	}
	close(out)
}

func main() {
	r := make(chan int)
	go double(21, r)
	fmt.Println(<-r)

	// exercise 2
	c := make(chan int, 3)
	c <- 1
	c <- 2
	fmt.Println(len(c), cap(c))
	fmt.Println(<-c, <-c)

	// exercise 4, with a buffer
	done := make(chan string, 1)
	done <- "broth"
	fmt.Println(<-done)
	// exercise 4, with another goroutine
	done2 := make(chan string)
	go func() { done2 <- "broth" }()
	fmt.Println(<-done2)

	// exercise 5
	prices := make(chan int)
	for _, p := range []int{8, 6, 12} {
		go func() { prices <- p }()
	}
	total := 0
	for range 3 {
		total += <-prices
	}
	fmt.Println(total)

	// exercise 8
	vegetables := make(chan string)
	peeled := make(chan string)
	go func() {
		vegetables <- "potato"
		vegetables <- "carrot"
		close(vegetables)
	}()
	go peel(vegetables, peeled)
	for v := range peeled {
		fmt.Println(v)
	}
}
