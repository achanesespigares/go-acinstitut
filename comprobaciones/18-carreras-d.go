package main

import (
	"fmt"
	"sync"
)

// ejercicio 5: la misma goroutine cierra dos veces el mismo candado
func main() {
	var mu sync.Mutex
	mu.Lock()
	fmt.Println("cerrado una vez")
	mu.Lock()
	fmt.Println("cerrado dos veces")
}
