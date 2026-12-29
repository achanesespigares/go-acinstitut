package main

import (
	"fmt"
	"unsafe"
)

type Dish struct {
	Name   string
	Price  int
	Gluten bool
}

func main() {
	tortilla := Dish{Name: "tortilla", Price: 8}
	fmt.Println(unsafe.Sizeof(tortilla))
	fmt.Println(unsafe.Offsetof(tortilla.Name), unsafe.Offsetof(tortilla.Price), unsafe.Offsetof(tortilla.Gluten))
	fmt.Println(unsafe.Sizeof(tortilla.Name), unsafe.Sizeof(tortilla.Price), unsafe.Sizeof(tortilla.Gluten))
	fmt.Println(unsafe.Alignof(tortilla))
}
