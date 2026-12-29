package main

import (
	"fmt"
	"sync"
)

// exercise 3: the counter passed without a pointer
func cook(dish string, wg sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("ready:", dish)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go cook("broth", wg)
	wg.Wait()
}
