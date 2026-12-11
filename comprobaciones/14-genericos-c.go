package main

import "fmt"

// ejercicio 3: int64 no está en Numero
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
	fmt.Println(suma([]int64{1, 2}))
}
