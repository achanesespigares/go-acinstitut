package main

import (
	"fmt"
	"sync"
	"time"
)

// exercise 4: merge does the waiting and the closing itself
func kitchen(dishes []string, seconds int) <-chan string {
	out := make(chan string)
	go func() {
		for _, p := range dishes {
			time.Sleep(time.Duration(seconds) * time.Second)
			out <- p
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
	wg.Wait()
	close(out)
	return out
}

func main() {
	hot := kitchen([]string{"broth", "stew"}, 2)
	cold := kitchen([]string{"salad", "gazpacho"}, 3)
	for p := range merge(hot, cold) {
		fmt.Println("at the pass:", p)
	}
}
