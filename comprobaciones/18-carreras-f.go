package main

// ejercicio 1: Luis llega a los 3 segundos; sale bien, pero la carrera sigue ahí

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	quedan := 1
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		if quedan > 0 {
			time.Sleep(2 * time.Second)
			quedan--
			fmt.Println(camarero, "vende croquetas")
		}
	}
	wg.Add(2)
	go vender("Ana", 0)
	go vender("Luis", 3)
	wg.Wait()
	fmt.Println("quedan:", quedan)
}
