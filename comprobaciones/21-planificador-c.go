package main

import (
	"fmt"
	"runtime"
	"time"
)

// un bucle sin llamadas a funciones: desde Go 1.14, Go se lo quita del fogón a los 10 ms
func main() {
	runtime.GOMAXPROCS(1)
	go func() {
		for {
		}
	}()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("main sigue")
}
