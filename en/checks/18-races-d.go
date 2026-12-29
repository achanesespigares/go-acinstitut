package main

import (
	"fmt"
	"sync"
)

// exercise 5: the same goroutine locks the same lock twice
func main() {
	var mu sync.Mutex
	mu.Lock()
	fmt.Println("locked once")
	mu.Lock()
	fmt.Println("locked twice")
}
