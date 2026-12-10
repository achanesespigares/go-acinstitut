package main

import "fmt"

type Plato struct {
	Nombre string
	Euros  int
}

type Bebida struct {
	Nombre string
	Grande bool
}

func main() {
	cosas := []any{Plato{"tortilla", 8}, Bebida{"caña", true}, 7}
	b := cosas[0].(Bebida)
	fmt.Println(b)
}
