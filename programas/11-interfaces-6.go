package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Plato struct {
	Nombre string
	Euros  int
}

func (p *Plato) Precio() int {
	return p.Euros
}

func buscar(nombre string) *Plato {
	return nil
}

func main() {
	p := buscar("pulpo")
	var c Cobrable = p
	fmt.Println(p == nil, c == nil)
}
