package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cortar(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("cortado")
}

func batir(wg *sync.WaitGroup) {
	defer wg.Done()
	vueltas := 0
	for i := 0; i < 3; i++ {
		vueltas++
	}
	fmt.Println("batido:", vueltas)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)
	go cortar(&wg)
	go batir(&wg)
	wg.Wait()
}
