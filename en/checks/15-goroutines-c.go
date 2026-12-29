package main

import "sync"

// exercise 6: one Done too many
func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	for range 3 {
		wg.Done()
	}
}
