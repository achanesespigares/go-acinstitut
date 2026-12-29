package main

import "fmt"

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	menu := map[string]Dish{"bravas": {"bravas", 6, false}}
	p := &menu["bravas"]
	fmt.Println(p)
}
