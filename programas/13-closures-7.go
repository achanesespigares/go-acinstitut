package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	carta := map[string]int{"tortilla": 8, "bravas": 6, "pulpo": 14}
	for _, plato := range slices.Sorted(maps.Keys(carta)) {
		fmt.Println(plato, carta[plato])
	}
}
