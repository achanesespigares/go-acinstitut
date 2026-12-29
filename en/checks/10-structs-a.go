package main

import "fmt"

type Table struct {
	Number int
	Diners int
}

func (m *Table) Seat(n int) {
	m.Diners += n
}

func (m Table) Clear() {
	m.Diners = 0
}

func (m *Table) ReallyClear() {
	m.Diners = 0
}

func main() {
	// exercise 1
	m1 := Table{Number: 7, Diners: 4}
	fmt.Println(m1)
	// exercise 2
	var m Table
	fmt.Println(m)
	// exercise 3
	a := Table{1, 4}
	b := a
	b.Diners = 6
	fmt.Println(a.Diners, b.Diners)
	// exercise 4
	table3 := Table{3, 2}
	table3.Seat(3)
	fmt.Println(table3.Diners)
	// exercise 5, and with a pointer receiver
	table := Table{2, 5}
	table.Clear()
	fmt.Println(table.Diners)
	table.ReallyClear()
	fmt.Println(table.Diners)
}
