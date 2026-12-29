package main

import (
	"fmt"
	"runtime"
)

var kept []byte

// exercise 8: allocating 200 MB, 1 MB at a time, keeping almost nothing
func main() {
	for range 200 {
		kept = make([]byte, 1<<20)
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Println("has the collector gone by?", m.NumGC > 0)
}
