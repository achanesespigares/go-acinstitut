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

func (p Plato) ParaCeliacos() bool {
	return !p.Gluten
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	tortilla.Subir(2)
	fmt.Println(tortilla.Precio, tortilla.ParaCeliacos())
}
