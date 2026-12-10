package main

import "fmt"

func main() {
	plato := "jamón"
	letras := []rune(plato)
	letras[0] = 'J'
	plato = string(letras)
	fmt.Println(plato, len(letras), len(plato))
}
