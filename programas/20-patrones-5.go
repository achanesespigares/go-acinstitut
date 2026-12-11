package main

import (
	"context"
	"fmt"
	"runtime"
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

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	numeros := turnos(ctx)
	for range 3 {
		n := <-numeros
		fmt.Println("turno", n)
	}
	cancel()
	time.Sleep(time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
