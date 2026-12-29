package main

import (
	"fmt"
	"time"
)

// exercise 7, in tenths of a second: one dish every tenth, 5 dishes; a clock of 2 tenths
const d = 100 * time.Millisecond

func kitchen(dishes chan string) {
	for range 5 {
		time.Sleep(d)
		dishes <- "dish"
	}
}

func versionA() time.Duration {
	dishes := make(chan string)
	go kitchen(dishes)
	t := time.Now()
	for {
		select {
		case <-dishes:
		case <-time.After(2 * d):
			return time.Since(t).Round(d)
		}
	}
}

func versionB() time.Duration {
	dishes := make(chan string)
	go kitchen(dishes)
	t := time.Now()
	limit := time.After(2 * d)
	for {
		select {
		case <-dishes:
		case <-limit:
			return time.Since(t).Round(d)
		}
	}
}

func main() {
	fmt.Println("A:", versionA())
	fmt.Println("B:", versionB())
}
