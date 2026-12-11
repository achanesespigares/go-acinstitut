package main

import "fmt"

func aplicar(precios []int, f func(int) int) []int {
	nuevos := make([]int, len(precios))
	for i, p := range precios {
		nuevos[i] = f(p)
	}
	return nuevos
}

func doble(x int) int {
	return x * 2
}

func main() {
	carta := []int{8, 6, 12}
	fmt.Println(aplicar(carta, doble))
	mitad := func(x int) int {
		return x / 2
	}
	fmt.Println(aplicar(carta, mitad))
}
