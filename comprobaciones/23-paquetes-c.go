package main

// Capítulo 23: dos cosas que no compilan. init no se puede llamar, y una variable del paquete que
// depende de sí misma (a través de una función) es un ciclo.

import "fmt"

var total = contar()

func contar() int {
	return total + 1
}

func init() {
	fmt.Println("preparo")
}

func main() {
	init()
	fmt.Println(total)
}
