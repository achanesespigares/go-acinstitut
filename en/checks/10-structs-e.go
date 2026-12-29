package main

import (
	"fmt"
	"unsafe"
)

type A struct {
	x bool
	y int64
	z bool
}

type B struct {
	y int64
	x bool
	z bool
}

func main() {
	fmt.Println(unsafe.Sizeof(A{}), unsafe.Sizeof(B{}))
	fmt.Println(unsafe.Offsetof(A{}.y), unsafe.Offsetof(A{}.z))
	fmt.Println(unsafe.Offsetof(B{}.x), unsafe.Offsetof(B{}.z))
}
