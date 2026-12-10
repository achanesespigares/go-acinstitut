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

func (b Bebida) String() string {
	if b.Grande {
		return b.Nombre + " grande"
	}
	return b.Nombre
}

type Postre struct {
	Nombre string
	Euros  int
}

func (p Postre) Precio() int {
	return p.Euros
}

func total(cuenta []Cobrable) int {
	suma := 0
	for _, c := range cuenta {
		suma += c.Precio()
	}
	return suma
}

func esBebida(c Cobrable) bool {
	_, ok := c.(Bebida)
	return ok
}

type Menu struct {
	Euros int
}

func (m *Menu) Precio() int {
	return m.Euros
}

var _ Cobrable = Plato{}

func main() {
	// ejercicio 1
	cuenta := []Cobrable{Plato{"tortilla", 8}, Bebida{"caña", 2, true}, Postre{"flan", 4}}
	fmt.Println(total(cuenta))
	// ejercicio 2
	cuenta = cuenta[:2]
	fmt.Println(len(cuenta), cuenta[1].Precio())
	// ejercicio 4
	fmt.Println(Bebida{"caña", 2, true})
	fmt.Println(Bebida{"caña", 2, false})
	// ejercicio 5
	fmt.Println(esBebida(cuenta[0]), esBebida(cuenta[1]))
	// ejercicio 6 (y apartado 4, arreglado)
	var c Cobrable = &Menu{12}
	fmt.Println(c.Precio())
}
