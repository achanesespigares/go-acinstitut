package main

import (
	"fmt"
	"unsafe"
)

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	fmt.Println(unsafe.Sizeof(tortilla))
	fmt.Println(unsafe.Offsetof(tortilla.Nombre), unsafe.Offsetof(tortilla.Precio), unsafe.Offsetof(tortilla.Gluten))
	fmt.Println(unsafe.Sizeof(tortilla.Nombre), unsafe.Sizeof(tortilla.Precio), unsafe.Sizeof(tortilla.Gluten))
	fmt.Println(unsafe.Alignof(tortilla))
}
