package main

import (
	"fmt"
	"unsafe"
)

type Billable interface {
	Price() int
}

type Dish struct {
	Name  string
	Euros int
}

func (p *Dish) Price() int {
	return p.Euros
}

type Tapa struct {
	Name  string
	Euros int
}

func (t Tapa) Price() int {
	return t.Euros
}

func find() Billable {
	var p *Dish
	return p
}

func findRight() Billable {
	return nil
}

func main() {
	// exercise 7
	fmt.Println(find() == nil, findRight() == nil)
	// exercise 8
	var c Billable = Tapa{"tortilla", 8}
	fmt.Println(unsafe.Sizeof(c), unsafe.Sizeof(Tapa{}))
	// section 6: calling Price with a nil *Dish inside
	var p *Dish
	c = p
	fmt.Println(c.Price())
}
