package main

import (
	"fmt"
	"sync"
)

// ejercicio 7: la función sin nombre lee plato mientras main la cambia
func main() {
	var wg sync.WaitGroup
	plato := "caldo"
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("listo:", plato)
	}()
	plato = "pan"
	wg.Wait()
}
