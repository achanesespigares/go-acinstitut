package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, segundos int, ventanilla chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	ventanilla <- plato
}

func main() {
	caliente := make(chan string)
	fria := make(chan string)
	go cocinar("caldo", 2, caliente)
	go cocinar("ensalada", 1, fria)
	for range 2 {
		select {
		case p := <-caliente:
			fmt.Println("de la cocina caliente:", p)
		case p := <-fria:
			fmt.Println("de la cocina fría:", p)
		}
	}
}
