package main

import "fmt"

func main() {
	pedido := "jamón con tomate"
	plato := pedido[:6]
	pedido += " y croquetas"
	fmt.Println(plato)
	fmt.Println(pedido)
}
