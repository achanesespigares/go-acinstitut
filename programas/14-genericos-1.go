package main

import (
	"fmt"
	"strings"
)

func aplicar[T any](xs []T, f func(T) T) []T {
	nuevos := make([]T, len(xs))
	for i, x := range xs {
		nuevos[i] = f(x)
	}
	return nuevos
}

func doble(x int) int {
	return x * 2
}

func main() {
	fmt.Println(aplicar([]int{8, 6, 12}, doble))
	fmt.Println(aplicar([]string{"pan", "vino"}, strings.ToUpper))
}
