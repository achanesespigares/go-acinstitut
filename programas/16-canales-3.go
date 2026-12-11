package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, segundos int, hecho chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	hecho <- plato
}

func main() {
	hecho := make(chan string)
	go cocinar("caldo", 3, hecho)
	go cocinar("verduras", 1, hecho)
	go cocinar("pan", 2, hecho)
	for range 3 {
		p := <-hecho
		fmt.Println("sale", p)
	}
}
