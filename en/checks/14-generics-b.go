package main

import (
	"cmp"
	"fmt"
)

// section 3: a Dish can't be ordered
type Dish struct {
	Name  string
	Euros int
}

func largest[T cmp.Ordered](xs []T) T {
	return xs[0]
}

func main() {
	fmt.Println(largest([]Dish{{"tortilla", 8}}))
}
