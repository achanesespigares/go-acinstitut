package main

import "fmt"

func nuevaCaja() *int {
	caja := 100
	return &caja
}

func main() {
	p := nuevaCaja()
	*p += 20
	fmt.Println(*p)
}
