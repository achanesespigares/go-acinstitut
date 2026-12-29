package main

import "fmt"

func split(servings, perTable int) (int, int) {
	return servings / perTable, servings % perTable
}

func main() {
	x := split(10, 3)
	fmt.Println(x)
}
