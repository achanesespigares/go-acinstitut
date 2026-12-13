package main

import (
	"fmt"
	"runtime"
)

func sala(entran <-chan chan string, mensajes <-chan string) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case linea := <-mensajes:
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	entran := make(chan chan string)
	mensajes := make(chan string)
	go sala(entran, mensajes)
	dormido := make(chan string)
	entran <- dormido
	mensajes <- "Ana: hola"
	mensajes <- "Ana: ¿hay alguien?"
	fmt.Println("enviado")
}
