package main

import "fmt"

// section 6 and exercise 7: how many copies of first there are in the executable
type Euros int

//go:noinline
func first[T any](xs []T) T {
	return xs[0]
}

func main() {
	a, b := "bread", 8
	e := Euros(3)
	fmt.Println(first([]int{8, 6}), first([]Euros{3, 4}))
	fmt.Println(*first([]*string{&a}), *first([]*int{&b}))
	fmt.Println(first([]float64{2.5}), first([]bool{true}), *first([]*Euros{&e}))
}
