package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Plato struct {
	Nombre string
	Euros  int
}

func (p Plato) Precio() int {
	return p.Euros
}

type Bebida struct {
	Nombre string
	Euros  int
	Grande bool
}

func (b Bebida) Precio() int {
	if b.Grande {
		return b.Euros + 1
	}
	return b.Euros
}

func main() {
	var c Cobrable
	fmt.Println(c == nil)
	c = Plato{"tortilla", 8}
	fmt.Println(c.Precio())
	c = Bebida{"caña", 2, true}
	fmt.Println(c.Precio())
}
