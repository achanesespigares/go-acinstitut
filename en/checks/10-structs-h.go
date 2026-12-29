package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

type Special struct {
	Dish
	Day string
}

func main() {
	today := Special{Dish{"lentils", 9, false}, "Thursday"}
	var p Dish = today
	fmt.Println(p)
}
