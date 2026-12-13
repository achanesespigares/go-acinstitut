package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
)

func sala(entran, salen <-chan chan string, mensajes <-chan string) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case c := <-salen:
			clientes = slices.DeleteFunc(clientes, func(x chan string) bool { return x == c })
			close(c)
		case linea := <-mensajes:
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
	fmt.Println("[" + nombre + "] (fuera)")
}

func main() {
	runtime.GOMAXPROCS(1)
	entran, salen := make(chan chan string), make(chan chan string)
	mensajes := make(chan string)
	go sala(entran, salen, mensajes)
	ana, luis := make(chan string), make(chan string)
	go pantalla("Ana", ana)
	go pantalla("Luis", luis)
	entran <- ana
	entran <- luis
	salen <- luis
	mensajes <- "Ana: ¿quedan croquetas?"
	time.Sleep(time.Second)
}
