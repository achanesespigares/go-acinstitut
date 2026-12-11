package main

import "fmt"

func vacia[T any]() []T {
	return nil
}

func main() {
	pedidos := vacia()
	fmt.Println(len(pedidos))
}
