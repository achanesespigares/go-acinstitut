package main

import (
	"fmt"
	"sync"
	"time"
)

// la libreta sin candado: tres goroutines escriben en el mismo mapa, una cada décima de segundo.
// Sin -race sale bien; con -race, aunque nunca escriban a la vez, se ve que nada las ordena
func main() {
	pedidos := map[string]int{}
	var wg sync.WaitGroup
	for i, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() {
			time.Sleep(time.Duration(i) * 100 * time.Millisecond)
			pedidos[p]++
		})
	}
	wg.Wait()
	fmt.Println(pedidos["bravas"], pedidos["croquetas"])
}
