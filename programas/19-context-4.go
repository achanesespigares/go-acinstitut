package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func cocinar(ctx context.Context, plato string, segundos int, wg *sync.WaitGroup) {
	defer wg.Done()
	select {
	case <-time.After(time.Duration(segundos) * time.Second):
		fmt.Println("listo:", plato)
	case <-ctx.Done():
		fmt.Println("anulado:", plato)
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar(ctx, "caldo", 1, &wg)
	go cocinar(ctx, "guiso", 4, &wg)
	go cocinar(ctx, "pan", 2, &wg)
	wg.Wait()
}
