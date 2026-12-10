package main

import "fmt"

func nueva() *int {
	mesas := 12
	return &mesas
}

func suma() int {
	caja := 2
	p := &caja
	return *p + 1
}

func main() {
	q := nueva()
	fmt.Println(*q, suma())
}
