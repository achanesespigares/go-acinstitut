package main

import "fmt"

func main() {
	var pedido uint8 = 254
	pedido++
	fmt.Println("Pedido", pedido)
	pedido++
	fmt.Println("Pedido", pedido)
}
