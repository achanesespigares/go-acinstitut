package main

import "fmt"

func main() {
	var cajas [4]int
	cajas[0] = 120
	cajas[3] = 80
	copia := cajas
	copia[0] = 1
	fmt.Println(cajas, copia, len(cajas))
}
