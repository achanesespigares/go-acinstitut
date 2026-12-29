package main

import (
	"fmt"
	"time"
)

// exercise 6
func main() {
	go func() {
		time.Sleep(time.Second)
		fmt.Println("kitchen: ready")
	}()
	select {}
}
