package main

import "fmt"

type Table struct {
	Number int
	Diners int
}

func (m *Table) Seat(n int) {
	m.Diners += n
}

type Patio struct {
	Table
	Heater bool
}

func main() {
	t := Patio{Table{9, 2}, true}
	t.Seat(2)
	fmt.Println(t.Diners, t)
}
