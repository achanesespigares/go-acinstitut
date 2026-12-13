package main

import (
	"fmt"
	"runtime"
	"time"
)

type Mensaje struct {
	De, Texto string
}

func sala(entran <-chan chan string, mensajes <-chan Mensaje) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case m := <-mensajes:
			linea := m.De + ": " + m.Texto
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func pantalla(nombre string, c <-chan string) {
	for linea := range c {
		fmt.Println("[" + nombre + "] " + linea)
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	entran := make(chan chan string)
	mensajes := make(chan Mensaje)
	go sala(entran, mensajes)
	ana, luis := make(chan string), make(chan string)
	go pantalla("Ana", ana)
	go pantalla("Luis", luis)
	entran <- ana
	entran <- luis
	mensajes <- Mensaje{"Ana", "¿quedan croquetas?"}
	mensajes <- Mensaje{"Luis", "dos"}
	time.Sleep(time.Second)
}
