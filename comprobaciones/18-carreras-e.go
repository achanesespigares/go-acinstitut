package main

import (
	"fmt"
	"sync"
)

// ejercicio 6: abrir un candado que está abierto
func main() {
	var mu sync.Mutex
	fmt.Println("abro")
	mu.Unlock()
}
