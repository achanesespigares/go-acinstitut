package main

import "fmt"

// apartado 6 y ejercicio 7: cuántas copias de primero hay en el ejecutable
type Euros int

//go:noinline
func primero[T any](xs []T) T {
	return xs[0]
}

func main() {
	a, b := "pan", 8
	e := Euros(3)
	fmt.Println(primero([]int{8, 6}), primero([]Euros{3, 4}))
	fmt.Println(*primero([]*string{&a}), *primero([]*int{&b}))
	fmt.Println(primero([]float64{2.5}), primero([]bool{true}), *primero([]*Euros{&e}))
}
