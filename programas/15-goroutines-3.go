package main

import (
	"fmt"
	"sync"
	"time"
)

func cocinar(plato string, segundos int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(segundos) * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar("caldo", 3, &wg)
	go cocinar("verduras", 1, &wg)
	go cocinar("pan", 2, &wg)
	wg.Wait()
	fmt.Println("¡a la mesa!")
}
