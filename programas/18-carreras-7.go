package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var quedan atomic.Int64
	quedan.Store(1)
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		if quedan.CompareAndSwap(1, 0) {
			fmt.Println(camarero, "vende croquetas")
		} else {
			fmt.Println(camarero, "no puede: ya no quedan")
		}
	}
	wg.Add(2)
	go vender("Ana", 0)
	go vender("Luis", 1)
	wg.Wait()
	fmt.Println("quedan:", quedan.Load())
}
