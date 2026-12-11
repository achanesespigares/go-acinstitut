package main

import (
	"cmp"
	"fmt"
)

// apartado 3: un Plato no se puede ordenar
type Plato struct {
	Nombre string
	Euros  int
}

func maximo[T cmp.Ordered](xs []T) T {
	return xs[0]
}

func main() {
	fmt.Println(maximo([]Plato{{"tortilla", 8}}))
}
