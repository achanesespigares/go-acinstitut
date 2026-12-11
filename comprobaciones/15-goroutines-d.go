package main

import (
	"fmt"
	"sync"
	"time"
)

// ejercicio 7: la función sin nombre lee plato mientras main la cambia.
// La pausa hace que go run escriba siempre lo mismo; la carrera sigue ahí,
// porque nada ordena la escritura de main y la lectura de la goroutine.
func main() {
	var wg sync.WaitGroup
	plato := "caldo"
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(time.Second)
		fmt.Println("listo:", plato)
	}()
	plato = "pan"
	wg.Wait()
}
