package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func cocinar(ctx context.Context, plato string, segundos int, hecho chan string) {
	select {
	case <-time.After(time.Duration(segundos) * time.Second):
		hecho <- plato
	case <-ctx.Done():
		return
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	hecho := make(chan string)
	go cocinar(ctx, "caldo", 5, hecho)
	select {
	case p := <-hecho:
		fmt.Println("sale", p)
	case <-ctx.Done():
		fmt.Println("anulado:", ctx.Err())
	}
	time.Sleep(time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
