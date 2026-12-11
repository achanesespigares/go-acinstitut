package main

import (
	"fmt"
	"sync"
	"time"
)

// Sin escribir: verduras y ensalada acaban a la vez, y su orden no está prometido.
func cocinar(plato string, segundos int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(segundos) * time.Second)
}

func cocinar2(plato string, segundos int) {
	time.Sleep(time.Duration(segundos) * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	// apartado 3 y ejercicio 1: con la ensalada, 4 en total, y tarda 3 segundos
	t := time.Now()
	var wg sync.WaitGroup
	wg.Add(4)
	go cocinar("caldo", 3, &wg)
	go cocinar("verduras", 1, &wg)
	go cocinar("pan", 2, &wg)
	go cocinar("ensalada", 1, &wg)
	wg.Wait()
	fmt.Println("tarda", time.Since(t).Round(time.Second))
	// ejercicio 4
	t = time.Now()
	var wg2 sync.WaitGroup
	wg2.Go(func() { cocinar2("caldo", 3) })
	wg2.Go(func() { cocinar2("verduras", 1) })
	wg2.Go(func() { cocinar2("pan", 2) })
	wg2.Wait()
	fmt.Println("tarda", time.Since(t).Round(time.Second))
	// ejercicio 5
	t = time.Now()
	var wg3 sync.WaitGroup
	for i := 1; i <= 5; i++ {
		wg3.Go(func() { time.Sleep(time.Duration(i) * time.Second) })
	}
	wg3.Wait()
	fmt.Println("tarda", time.Since(t).Round(time.Second))
}
