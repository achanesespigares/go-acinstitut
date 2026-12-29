package main

import (
	"fmt"
	"strconv"
)

type Dish struct {
	Name  string
	Euros int
}

func (p Dish) String() string {
	return p.Name + ", " + strconv.Itoa(p.Euros) + " €"
}

func main() {
	tortilla := Dish{"tortilla", 8}
	fmt.Println(tortilla)
}
