package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	// ejercicio 1: contar letras
	letras := map[rune]int{}
	for _, r := range "patatas" {
		letras[r]++
	}
	fmt.Println(letras['a'], letras['t'], len(letras))
	// ejercicio 2
	stock := map[string]int{"pan": 3}
	stock["pan"]--
	stock["vino"]--
	fmt.Println(stock, len(stock))
	// ejercicio 3: invertir
	precio := map[string]int{"bravas": 6, "sopa": 5}
	plato := map[int]string{}
	for p, e := range precio {
		plato[e] = p
	}
	fmt.Println(plato)
	// ejercicio 4: el más pedido
	pedidos := map[string]int{"bravas": 3, "sopa": 1, "croquetas": 2}
	mejor, veces := "", 0
	for p, n := range pedidos {
		if n > veces {
			mejor, veces = p, n
		}
	}
	fmt.Println(mejor, veces)
	// ejercicio 5: palabras
	cuenta := map[string]int{}
	for _, w := range strings.Fields("una de bravas y una de croquetas") {
		cuenta[w]++
	}
	fmt.Println(cuenta)
	// ejercicio 6: carta ordenada
	for _, p := range slices.Sorted(maps.Keys(precio)) {
		fmt.Println(p, precio[p])
	}
	// ejercicio 7: conjunto
	vistos := map[string]bool{}
	for _, w := range []string{"sopa", "flan", "sopa"} {
		vistos[w] = true
	}
	fmt.Println(len(vistos), vistos["sopa"], vistos["pan"])
	// orden al azar: cuántas veces sale primero cada plato en 1000 recorridos
	primero := map[string]int{}
	for range 1000 {
		for p := range pedidos {
			primero[p]++
			break
		}
	}
	fmt.Println(len(primero))
}
