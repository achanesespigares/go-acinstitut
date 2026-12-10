package main

import "fmt"

func main() {
	cocina, sala := "Ana", "Luis"
	cocina, sala = sala, cocina
	fmt.Println("Cocina:", cocina)
	fmt.Println("Sala:", sala)
}
