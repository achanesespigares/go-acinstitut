package main

import "fmt"

func newRegister() *int {
	register := 100
	return &register
}

func main() {
	p := newRegister()
	*p += 20
	fmt.Println(*p)
}
