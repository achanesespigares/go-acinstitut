package main

import (
	"context"
	"fmt"
	"runtime"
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

// ejercicio 2
func cocinarBien(ctx context.Context, plato string, segundos int, ventanilla chan string) {
	select {
	case <-time.After(time.Duration(segundos) * time.Second):
	case <-ctx.Done():
		return
	}
	select {
	case ventanilla <- plato:
	case <-ctx.Done():
	}
}

func main() {
	// ejercicio 1: el plazo, a 5 segundos
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	var wg sync.WaitGroup
	wg.Add(3)
	go cocinar(ctx, "caldo", 1, &wg)
	go cocinar(ctx, "guiso", 4, &wg)
	go cocinar(ctx, "pan", 2, &wg)
	wg.Wait()
	cancel()

	// ejercicio 2
	ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
	caliente := make(chan string)
	go cocinarBien(ctx, "caldo", 5, caliente)
	select {
	case p := <-caliente:
		fmt.Println("sale", p)
	case <-ctx.Done():
		fmt.Println("el caldo tarda demasiado: sirvo pan")
	}
	time.Sleep(4 * time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
	cancel()

	// ejercicio 3
	ctx, cancel = context.WithCancel(context.Background())
	fmt.Println(ctx.Err())
	cancel()
	cancel()
	fmt.Println(ctx.Err())

	// ejercicio 5
	platos := make(chan string)
	go func() {
		for {
			time.Sleep(time.Second)
			platos <- "plato"
		}
	}()
	ctx, cancel = context.WithTimeout(context.Background(), 3500*time.Millisecond)
	n := 0
contar:
	for {
		select {
		case <-platos:
			n++
		case <-ctx.Done():
			fmt.Println(n)
			break contar
		}
	}
	cancel()

	// ejercicio 6
	servicio, cerrar := context.WithCancel(context.Background())
	mesa4, irse := context.WithTimeout(servicio, time.Second)
	time.AfterFunc(3*time.Second, cerrar)
	time.Sleep(2 * time.Second)
	fmt.Println(servicio.Err(), mesa4.Err())
	irse()

	// ejercicio 7: el padre a 2 segundos, el hijo a 5
	padre, c1 := context.WithTimeout(context.Background(), 2*time.Second)
	hijo, c2 := context.WithTimeout(padre, 5*time.Second)
	t := time.Now()
	<-hijo.Done()
	fmt.Println(time.Since(t).Round(time.Second), hijo.Err())
	c2()
	c1()

	// ejercicio 8
	ctx, cancel = context.WithCancel(context.Background())
	context.AfterFunc(ctx, func() {
		fmt.Println("recoger la mesa 4")
	})
	fmt.Println("la mesa 4 pide la cuenta")
	cancel()
	time.Sleep(time.Second)
}
