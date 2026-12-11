package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cocinar(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("listo:", plato)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar("caldo", &wg)
	go cocinar("guiso", &wg)
	go cocinar("pan", &wg)
	wg.Wait()
}
