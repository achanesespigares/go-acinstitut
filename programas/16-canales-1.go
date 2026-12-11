package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, hecho chan string) {
	time.Sleep(2 * time.Second)
	hecho <- plato
}

func main() {
	hecho := make(chan string)
	go cocinar("caldo", hecho)
	fmt.Println("esperando el caldo…")
	p := <-hecho
	fmt.Println("listo:", p)
}
