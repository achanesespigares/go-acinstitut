package main

import "fmt"

func main() {
	precio := 10
	precio = 12
	plato := "sopa"
	fmt.Println(precio, plato)
	a, b, c := 1, 2, 3
	a, b, c = b, c, a
	fmt.Println(a, b, c)
	comensales := 4
	fmt.Println("Total:", float64(comensales)*12.5)
}
