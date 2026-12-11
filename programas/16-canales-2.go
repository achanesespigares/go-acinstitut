package main

import (
	"fmt"
	"time"
)

func cocinar(hecho chan string) {
	time.Sleep(1 * time.Second)
	fmt.Println("cocina: el caldo está listo")
	hecho <- "caldo"
}

func main() {
	hecho := make(chan string)
	go cocinar(hecho)
	time.Sleep(3 * time.Second)
	p := <-hecho
	fmt.Println("main: recojo el", p)
}
