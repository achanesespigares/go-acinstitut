package main

import "fmt"

func main() {
	pedidos := map[any]int{}
	pedidos["tortilla"]++
	pedidos[[]string{"pan", "aceite"}]++
	fmt.Println(pedidos)
}
