package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func fregar(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("platos fregados")
}

func cocinar(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Second)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(3)
	go fregar(&wg)
	go cocinar(&wg)
	go cocinar(&wg)
	wg.Wait()
	fmt.Println("todo listo")
}
