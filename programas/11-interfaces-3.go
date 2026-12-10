package main

import (
	"fmt"
	"strconv"
)

type Plato struct {
	Nombre string
	Euros  int
}

func (p Plato) String() string {
	return p.Nombre + ", " + strconv.Itoa(p.Euros) + " €"
}

func main() {
	tortilla := Plato{"tortilla", 8}
	fmt.Println(tortilla)
}
