package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

type DelDia struct {
	Plato
	Dia string
}

func main() {
	hoy := DelDia{Plato{"lentejas", 9, false}, "jueves"}
	var p Plato = hoy
	fmt.Println(p)
}
