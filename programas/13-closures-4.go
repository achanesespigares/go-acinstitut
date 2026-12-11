package main

import "fmt"

func main() {
	var avisos []func()
	for _, mesa := range []int{3, 5, 7} {
		avisos = append(avisos, func() {
			fmt.Println("mesa", mesa, "lista")
		})
	}
	for _, avisa := range avisos {
		avisa()
	}
}
