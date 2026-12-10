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

func total(cuenta []Cobrable) int {
	suma := 0
	for _, c := range cuenta {
		suma += c.Precio()
	}
	return suma
}

func main() {
	cuenta := []Cobrable{Plato{"tortilla", 8}, Bebida{"caña", 2, true}}
	fmt.Println(total(cuenta))
}
