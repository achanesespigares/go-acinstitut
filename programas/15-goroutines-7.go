package main

import (
	"fmt"
	"sync"
)

func cocinar(platos []string, i int, wg *sync.WaitGroup) {
	fmt.Println("listo:", platos[i])
	wg.Done()
}

func main() {
	defer func() {
		fmt.Println("main recoge:", recover())
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go cocinar([]string{"caldo", "pan"}, 5, &wg)
	wg.Wait()
}
