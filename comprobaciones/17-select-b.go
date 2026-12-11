package main

import (
	"fmt"
	"time"
)

// ejercicio 6
func main() {
	go func() {
		time.Sleep(time.Second)
		fmt.Println("cocina: listo")
	}()
	select {}
}
