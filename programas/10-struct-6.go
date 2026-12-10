package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	carta := map[string]Plato{
		"bravas": {"bravas", 6, false},
	}
	carta["bravas"].Precio = 7
	fmt.Println(carta)
}
