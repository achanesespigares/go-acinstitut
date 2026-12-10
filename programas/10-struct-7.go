package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func (p *Plato) Subir(n int) {
	p.Precio += n
}

type DelDia struct {
	Plato
	Dia string
}

func main() {
	hoy := DelDia{Plato{"lentejas", 9, false}, "jueves"}
	hoy.Subir(1)
	fmt.Println(hoy.Nombre, hoy.Precio, hoy.Dia)
}
