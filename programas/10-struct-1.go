package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	var vacio Plato
	fmt.Println(tortilla)
	fmt.Println(vacio)
}
