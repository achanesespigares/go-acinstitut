package main

import (
	"fmt"
	"runtime"
)

type Mesa struct {
	Numero int
	Junto  *Mesa
}

var recogidas = make(chan int, 2)

func avisar(numero int) {
	recogidas <- numero
}

func main() {
	a := &Mesa{Numero: 4}
	b := &Mesa{Numero: 7}
	a.Junto = b
	b.Junto = a
	runtime.AddCleanup(a, avisar, a.Numero)
	runtime.AddCleanup(b, avisar, b.Numero)
	a, b = nil, nil
	runtime.GC()
	primera, segunda := <-recogidas, <-recogidas
	fmt.Println("recogidas las mesas", min(primera, segunda), "y", max(primera, segunda))
}
