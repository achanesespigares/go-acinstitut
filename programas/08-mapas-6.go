package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	pedidos := map[string]int{"sopa": 1, "bravas": 3, "croquetas": 2}
	for _, plato := range slices.Sorted(maps.Keys(pedidos)) {
		fmt.Println(plato, pedidos[plato])
	}
}
