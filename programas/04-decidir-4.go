package main

import "fmt"

func main() {
	dia := 3
	switch dia {
	case 1:
		fmt.Println("Lunes: cerrado")
	case 2, 3, 4:
		fmt.Println("Menú del día")
	default:
		fmt.Println("Carta")
	}
}
