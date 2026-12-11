package main

import (
	"context"
	"fmt"
	"time"
)

func camarero(ctx context.Context, pedidos chan string) {
	for {
		select {
		case p := <-pedidos:
			fmt.Println("lleva", p)
		case <-ctx.Done():
			fmt.Println("camarero: se acabó el turno")
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	pedidos := make(chan string)
	go camarero(ctx, pedidos)
	pedidos <- "bravas"
	pedidos <- "croquetas"
	cancel()
	time.Sleep(time.Second)
}
