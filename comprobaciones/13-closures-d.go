package main

import "fmt"

// Lo que Go pone en el montón: la n del dispensador y el presupuesto, que cambian después de
// guardarlos en una closure. La mesa de cada vuelta no: la closure se guarda su valor.
func dispensador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	carne := dispensador()
	fmt.Println(carne())
	presupuesto := 10
	cabe := func(p int) bool {
		return p <= presupuesto
	}
	presupuesto = 15
	fmt.Println(cabe(12))
	var avisos []func()
	for _, mesa := range []int{3, 5, 7} {
		avisos = append(avisos, func() {
			fmt.Println("mesa", mesa, "lista")
		})
	}
	avisos[1]()
}
