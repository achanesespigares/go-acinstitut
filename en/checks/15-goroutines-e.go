package main

import (
	"fmt"
	"sync"
)

// exercise 8: each goroutine recovers from its own panic
func cook(dishes []string, i int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("cook recovers:", r)
		}
	}()
	fmt.Println("ready:", dishes[i])
}

func main() {
	defer func() {
		fmt.Println("main recovers:", recover())
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go cook([]string{"broth", "bread"}, 5, &wg)
	wg.Wait()
}
