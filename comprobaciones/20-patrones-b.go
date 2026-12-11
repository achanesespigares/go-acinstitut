package main

import (
	"fmt"
	"sync"
	"time"
)

// ejercicio 4: juntar espera y cierra ella misma
func cocina(platos []string, segundos int) <-chan string {
	sale := make(chan string)
	go func() {
		for _, p := range platos {
			time.Sleep(time.Duration(segundos) * time.Second)
			sale <- p
		}
		close(sale)
	}()
	return sale
}

func juntar(entradas ...<-chan string) <-chan string {
	sale := make(chan string)
	var wg sync.WaitGroup
	for _, e := range entradas {
		wg.Go(func() {
			for p := range e {
				sale <- p
			}
		})
	}
	wg.Wait()
	close(sale)
	return sale
}

func main() {
	caliente := cocina([]string{"caldo", "guiso"}, 2)
	fria := cocina([]string{"ensalada", "gazpacho"}, 3)
	for p := range juntar(caliente, fria) {
		fmt.Println("al pase:", p)
	}
}
