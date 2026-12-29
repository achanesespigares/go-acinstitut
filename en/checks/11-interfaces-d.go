package main

import "fmt"

type Dish struct {
	Name  string
	Euros int
}

type Drink struct {
	Name  string
	Large bool
}

func main() {
	things := []any{Dish{"tortilla", 8}, Drink{"beer", true}, 7}
	b := things[0].(Drink)
	fmt.Println(b)
}
