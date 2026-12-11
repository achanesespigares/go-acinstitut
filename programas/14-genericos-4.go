package main

import "fmt"

type Euros int

type Numero interface {
	~int | ~float64
}

func suma[T Numero](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(suma([]float64{2.5, 1.25}))
	fmt.Println(suma([]Euros{8, 6, 12}))
}
