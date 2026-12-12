package main

import "fmt"

var carta = []string{"sopa", "guiso"}
var platos = contar(carta)

func contar(c []string) int {
	return len(c)
}

func init() {
	carta = append(carta, "flan")
	fmt.Println("init: la carta tiene", len(carta), "platos")
}

func main() {
	fmt.Println("main: platos vale", platos)
}
