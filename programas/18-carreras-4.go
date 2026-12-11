package main

import (
	"fmt"
	"sync"
)

type Libreta struct {
	mu      sync.Mutex
	pedidos map[string]int
}

func (l *Libreta) Apunta(plato string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pedidos[plato]++
}

func main() {
	libreta := &Libreta{pedidos: map[string]int{}}
	var wg sync.WaitGroup
	for _, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() {
			libreta.Apunta(p)
		})
	}
	wg.Wait()
	fmt.Println(libreta.pedidos["bravas"], libreta.pedidos["croquetas"])
}
