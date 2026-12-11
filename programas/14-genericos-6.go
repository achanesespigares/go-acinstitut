package main

import "fmt"

type Euros int

func primero[T any](xs []T) T {
	return xs[0]
}

func main() {
	a, b := "pan", 8
	fmt.Println(primero([]int{8, 6}))
	fmt.Println(primero([]Euros{3, 4}))
	fmt.Println(*primero([]*string{&a}))
	fmt.Println(*primero([]*int{&b}))
}
