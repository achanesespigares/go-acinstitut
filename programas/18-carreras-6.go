package main

import (
	"fmt"
	"sync"
	"time"
)

func preparar(cocinero string, primero, segundo *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	primero.Lock()
	time.Sleep(time.Second)
	segundo.Lock()
	fmt.Println(cocinero, "corta el pan")
	segundo.Unlock()
	primero.Unlock()
}

func main() {
	var cuchillo, tabla sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)
	go preparar("Ana", &cuchillo, &tabla, &wg)
	go preparar("Luis", &tabla, &cuchillo, &wg)
	wg.Wait()
}
