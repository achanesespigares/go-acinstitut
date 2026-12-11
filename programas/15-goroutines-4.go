package main

import (
	"fmt"
	"sync"
	"time"
)

type Comanda struct {
	Plato    string
	Segundos int
}

func main() {
	comandas := []Comanda{{"caldo", 3}, {"verduras", 1}, {"pan", 2}}
	var wg sync.WaitGroup
	for _, c := range comandas {
		wg.Go(func() {
			time.Sleep(time.Duration(c.Segundos) * time.Second)
			fmt.Println("listo:", c.Plato)
		})
	}
	wg.Wait()
	fmt.Println("¡a la mesa!")
}
