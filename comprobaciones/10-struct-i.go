package main

import "fmt"

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	a := Plato{"croquetas", 9, true}
	b := a
	fmt.Println(a == b)
	b.Precio = 10
	fmt.Println(a == b)
	pedidos := map[Plato]int{}
	pedidos[a]++
	pedidos[a]++
	fmt.Println(pedidos[a])
}
