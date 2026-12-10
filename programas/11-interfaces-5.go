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

func describir(x any) string {
	switch v := x.(type) {
	case Plato:
		return "plato: " + v.Nombre
	case Bebida:
		if v.Grande {
			return "bebida grande: " + v.Nombre
		}
		return "bebida: " + v.Nombre
	default:
		return "otra cosa"
	}
}

func main() {
	cosas := []any{Plato{"tortilla", 8}, Bebida{"caña", true}, 7}
	for _, x := range cosas {
		fmt.Println(describir(x))
	}
	b, ok := cosas[0].(Bebida)
	fmt.Println(b, ok)
}
