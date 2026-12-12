package main

import (
	"fmt"
	"runtime"
)

type Comanda struct {
	Mesa  int
	Plato string
}

var recogidas = make(chan int)

func avisar(mesa int) {
	recogidas <- mesa
}

func main() {
	p := &Comanda{4, "caldo"}
	runtime.AddCleanup(p, avisar, p.Mesa)
	p = nil
	runtime.GC()
	mesa := <-recogidas
	fmt.Println("recogida la comanda de la mesa", mesa)
}
