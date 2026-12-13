package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Par struct {
	Palabra string
	Veces   int
}

func main() {
	palabras := strings.Fields("la venta y la sierra y la mancha")
	cuenta := map[string]int{}
	for _, p := range palabras {
		cuenta[p]++
	}
	pares := []Par{}
	for p, n := range cuenta {
		pares = append(pares, Par{p, n})
	}
	slices.SortFunc(pares, func(a, b Par) int {
		return cmp.Or(cmp.Compare(b.Veces, a.Veces), strings.Compare(a.Palabra, b.Palabra))
	})
	fmt.Println(pares)
}
