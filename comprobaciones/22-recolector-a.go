package main

import "fmt"

type Comanda struct {
	Mesa  int
	Plato string
}

func enLaPila(mesa int) Comanda {
	return Comanda{mesa, "caldo"}
}

func enLaCamara(mesa int) *Comanda {
	return &Comanda{mesa, "guiso"}
}

func main() {
	a := enLaPila(4)
	b := enLaCamara(7)
	fmt.Println(a.Plato, b.Plato)
}
