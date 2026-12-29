package main

import (
	"fmt"
	"runtime"
	"time"
)

// a loop without function calls: since Go 1.14, Go takes it off the burner after 10 ms
func main() {
	runtime.GOMAXPROCS(1)
	go func() {
		for {
		}
	}()
	time.Sleep(100 * time.Millisecond)
	fmt.Println("main goes on")
}
