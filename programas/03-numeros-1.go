package main

import "fmt"

func main() {
	croquetas := 17
	platos := 5
	fmt.Println("En cada plato:", croquetas/platos)
	fmt.Println("Sobran:", croquetas%platos)
}
