//go:build go1.21

// Antes de Go 1.22: una sola variable para todo el bucle. La línea de arriba pide las reglas de Go 1.21.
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
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i * i })
	}
	fmt.Println(fs[0](), fs[1](), fs[2]())
}
