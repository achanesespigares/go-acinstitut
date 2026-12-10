package main

import "fmt"

func subir(precios map[string]int) {
	for plato := range precios {
		precios[plato]++
	}
}

func main() {
	precios := map[string]int{"bravas": 6, "sopa": 5}
	subir(precios)
	fmt.Println(precios)
}
