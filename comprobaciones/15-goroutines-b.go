package main

import (
	"fmt"
	"sync"
)

// ejercicio 3: el contador pasado sin puntero
func cocinar(plato string, wg sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("listo:", plato)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(1)
	go cocinar("caldo", wg)
	wg.Wait()
}
