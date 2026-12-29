package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	a := Dish{"croquetas", 9, true}
	b := a
	fmt.Println(a == b)
	b.Price = 10
	fmt.Println(a == b)
	orders := map[Dish]int{}
	orders[a]++
	orders[a]++
	fmt.Println(orders[a])
}
