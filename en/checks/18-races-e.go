package main

import (
	"fmt"
	"sync"
)

// exercise 6: unlocking a lock that isn't locked
func main() {
	var mu sync.Mutex
	fmt.Println("unlocking")
	mu.Unlock()
}
