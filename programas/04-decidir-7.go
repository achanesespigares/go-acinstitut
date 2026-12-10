package main

import "fmt"

func main() {
	var pedidos uint8 = 16
	for {
		pedidos *= 2
		if pedidos == 0 {
			break
		}
		fmt.Println(pedidos)
	}
	fmt.Println("Ha dado la vuelta")
}
