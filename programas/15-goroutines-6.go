package main

import (
	"fmt"
	"sync"
)

func cocinar(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("listo:", plato)
}

func main() {
	var wg sync.WaitGroup
	plato := "caldo"
	wg.Add(1)
	go cocinar(plato, &wg)
	plato = "pan"
	wg.Wait()
	fmt.Println("en main, plato es", plato)
}
