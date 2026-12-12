package main

import "fmt"

type Comanda struct {
	Mesa  int
	Plato string
}

func nueva(mesa int, plato string) *Comanda {
	return &Comanda{mesa, plato}
}

func main() {
	p := nueva(4, "caldo")
	q := p
	p = nil
	fmt.Println(q.Plato)
	q = nil
	fmt.Println("nadie apunta a la comanda de la mesa 4")
}
