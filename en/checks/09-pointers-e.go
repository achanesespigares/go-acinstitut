package main

import "fmt"

func newTables() *int {
	tables := 12
	return &tables
}

func sum() int {
	register := 2
	p := &register
	return *p + 1
}

func main() {
	q := newTables()
	fmt.Println(*q, sum())
}
