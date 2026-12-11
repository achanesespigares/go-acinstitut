package main

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"sync"
	"time"
)

func turnos(ctx context.Context) <-chan int {
	sale := make(chan int)
	go func() {
		defer close(sale)
		for n := 1; ; n++ {
			select {
			case sale <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return sale
}

func traer(verduras ...string) <-chan string {
	sale := make(chan string)
	go func() {
		for _, v := range verduras {
			sale <- v
		}
		close(sale)
	}()
	return sale
}

func pelar(entra <-chan string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			pelada := v + " pelada"
			sale <- pelada
		}
		close(sale)
	}()
	return sale
}

func cortar(entra <-chan string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			cortada := v + " y cortada"
			sale <- cortada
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
	go func() {
		wg.Wait()
		close(sale)
	}()
	return sale
}

func main() {
	// ejercicio 5: sin cancel
	ctx, cancel := context.WithCancel(context.Background())
	numeros := turnos(ctx)
	for range 3 {
		n := <-numeros
		fmt.Println("turno", n)
	}
	_ = cancel
	time.Sleep(time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())

	// ejercicio 7: dos peladores; el orden no está garantizado, así que se ordena
	var salen []string
	verduras := traer("patata", "zanahoria")
	for v := range cortar(juntar(pelar(verduras), pelar(verduras))) {
		salen = append(salen, v)
	}
	slices.Sort(salen)
	fmt.Println(len(salen), salen)
}
