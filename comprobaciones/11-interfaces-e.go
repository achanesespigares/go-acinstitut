package main

import (
	"fmt"
	"unsafe"
)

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

type Tapa struct {
	Nombre string
	Euros  int
}

func (t Tapa) Precio() int {
	return t.Euros
}

func buscar() Cobrable {
	var p *Plato
	return p
}

func buscarBien() Cobrable {
	return nil
}

func main() {
	// ejercicio 7
	fmt.Println(buscar() == nil, buscarBien() == nil)
	// ejercicio 8
	var c Cobrable = Tapa{"tortilla", 8}
	fmt.Println(unsafe.Sizeof(c), unsafe.Sizeof(Tapa{}))
	// apartado 6: llamar a Precio con un *Plato nil dentro
	var p *Plato
	c = p
	fmt.Println(c.Precio())
}
