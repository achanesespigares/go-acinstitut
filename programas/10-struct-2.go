package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	copia := tortilla
	copia.Precio = 9
	fmt.Println(tortilla.Precio, copia.Precio)
}
