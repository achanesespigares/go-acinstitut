package main

import "sync"

// ejercicio 6: un Done de más
func main() {
	var wg sync.WaitGroup
	wg.Add(2)
	for range 3 {
		wg.Done()
	}
}
