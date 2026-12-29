package main

import "fmt"

type Table struct {
	Number int
	Diners int
}

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	// exercise 6, first way: get it, change it and store it
	tables := map[int]Table{1: {1, 4}}
	m := tables[1]
	m.Diners = 2
	tables[1] = m
	fmt.Println(tables)
	// exercise 6, second way: store addresses
	others := map[int]*Table{1: {1, 4}}
	others[1].Diners = 2
	fmt.Println(*others[1])
	// section 6, both ways
	menu := map[string]Dish{"bravas": {"bravas", 6, false}}
	p := menu["bravas"]
	p.Price = 7
	menu["bravas"] = p
	fmt.Println(menu)
	pointers := map[string]*Dish{"bravas": {"bravas", 6, false}}
	pointers["bravas"].Price = 7
	fmt.Println(*pointers["bravas"])
}
