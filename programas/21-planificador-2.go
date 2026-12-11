package main

import (
	"fmt"
	"runtime"
	"sync"
)

func remover(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	for vuelta := 1; vuelta <= 2; vuelta++ {
		fmt.Println(plato, vuelta)
		runtime.Gosched()
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)
	go remover("caldo", &wg)
	go remover("guiso", &wg)
	wg.Wait()
}
