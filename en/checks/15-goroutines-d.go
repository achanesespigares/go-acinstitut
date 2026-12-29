package main

import (
	"fmt"
	"sync"
	"time"
)

// exercise 7: the anonymous function reads dish while main changes it.
// The pause makes go run always print the same thing; the race is still there,
// because nothing orders main's write and the goroutine's read.
func main() {
	var wg sync.WaitGroup
	dish := "broth"
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(time.Second)
		fmt.Println("ready:", dish)
	}()
	dish = "bread"
	wg.Wait()
}
