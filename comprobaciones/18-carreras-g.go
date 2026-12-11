package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	quedan := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		mu.Lock()
		if quedan == 0 {
			fmt.Println(camarero, "no puede: ya no quedan")
			return
		}
		quedan--
		fmt.Println(camarero, "vende croquetas")
		mu.Unlock()
	}
	wg.Add(3)
	go vender("Ana", 0)
	go vender("Luis", 1)
	go vender("Marta", 2)
	wg.Wait()
	fmt.Println("quedan:", quedan)
}
