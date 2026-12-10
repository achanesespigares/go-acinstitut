package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	carta := []Plato{
		{"tortilla", 8, false},
		{"croquetas", 9, true},
	}
	for _, p := range carta {
		p.Precio++
		fmt.Println(p.Nombre, p.Precio)
	}
	fmt.Println(carta)
	for i := range carta {
		carta[i].Precio++
	}
	fmt.Println(carta)
}
