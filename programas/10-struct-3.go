package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func subir(p *Plato, n int) {
	p.Precio += n
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	subir(&tortilla, 2)
	fmt.Println(tortilla.Precio)
}
