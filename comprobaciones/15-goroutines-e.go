package main

import (
	"fmt"
	"sync"
)

// ejercicio 8: cada goroutine recoge su propio pánico
func cocinar(platos []string, i int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("cocinar recoge:", r)
		}
	}()
	fmt.Println("listo:", platos[i])
}

func main() {
	defer func() {
		fmt.Println("main recoge:", recover())
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go cocinar([]string{"caldo", "pan"}, 5, &wg)
	wg.Wait()
}
