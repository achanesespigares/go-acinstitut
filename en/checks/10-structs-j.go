package main

import (
	"encoding/json"
	"fmt"
)

type Dish struct {
	Name   string `json:"name"`
	Price  int    `json:"price"`
	Gluten bool   `json:"-"`
}

type Drink struct {
	Name  string `json:"name"`
	price int
}

func main() {
	tortilla := Dish{Name: "tortilla", Price: 8}
	b, _ := json.Marshal(tortilla)
	fmt.Println(string(b))
	c, _ := json.Marshal(Drink{"water", 2})
	fmt.Println(string(c))
}
