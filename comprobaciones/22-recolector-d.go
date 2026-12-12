package main

import (
	"fmt"
	"runtime"
)

var guardo []byte

// ejercicio 8: reservar 200 MB, de 1 MB en 1 MB, sin guardar casi nada
func main() {
	for range 200 {
		guardo = make([]byte, 1<<20)
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("ha pasado el recolector:", m.NumGC > 0)
}
