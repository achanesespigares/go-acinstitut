package main

import "fmt"

type Plato struct {
	Nombre    string
	Precio    int
	Alergenos []string
}

func main() {
	a := Plato{"croquetas", 9, []string{"gluten", "leche"}}
	b := a
	fmt.Println(a == b)
}
