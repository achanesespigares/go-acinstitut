package main

import "fmt"

func main() {
	comandas := []string{"bravas", "croquetas", "bravas", "sopa", "bravas"}
	pedidos := map[string]int{}
	for _, c := range comandas {
		pedidos[c]++
	}
	fmt.Println(pedidos)
}
