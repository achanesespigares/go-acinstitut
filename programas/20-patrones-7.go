package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func pelar(ctx context.Context, patatas <-chan string, parar context.CancelCauseFunc, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range patatas {
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return
		}
		if p == "podrida" {
			parar(errors.New("había una patata podrida"))
			return
		}
	}
}

func main() {
	ctx, parar := context.WithCancelCause(context.Background())
	patatas := make(chan string, 6)
	for _, p := range []string{"buena", "buena", "podrida", "buena", "buena", "buena"} {
		patatas <- p
	}
	close(patatas)
	var wg sync.WaitGroup
	wg.Add(2)
	go pelar(ctx, patatas, parar, &wg)
	go pelar(ctx, patatas, parar, &wg)
	wg.Wait()
	fmt.Println("parado:", context.Cause(ctx))
}
