package main

import (
	"fmt"
	"runtime"
	"time"
)

func cocinar(plato string, segundos int, ventanilla chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	ventanilla <- plato
}

func main() {
	caliente := make(chan string)
	go cocinar("caldo", 5, caliente)
	select {
	case p := <-caliente:
		fmt.Println("sale", p)
	case <-time.After(3 * time.Second):
		fmt.Println("el caldo tarda demasiado: sirvo pan")
	}
	time.Sleep(4 * time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
