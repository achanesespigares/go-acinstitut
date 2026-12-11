package main

import (
	"context"
	"fmt"
	"time"
)

func cocinar(ctx context.Context, plato string, hecho chan string) {
	select {
	case <-time.After(5 * time.Second):
		hecho <- plato
	case <-ctx.Done():
		fmt.Println("cocina: deja el", plato, "-", ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	hecho := make(chan string)
	go cocinar(ctx, "caldo", hecho)
	time.Sleep(2 * time.Second)
	fmt.Println("la mesa 4 se va")
	cancel()
	time.Sleep(time.Second)
	fmt.Println("fin del servicio")
}
