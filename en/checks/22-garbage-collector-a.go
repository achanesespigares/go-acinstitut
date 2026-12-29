package main

import "fmt"

type Ticket struct {
	Table int
	Dish  string
}

func onTheStack(table int) Ticket {
	return Ticket{table, "broth"}
}

func inTheFridge(table int) *Ticket {
	return &Ticket{table, "stew"}
}

func main() {
	a := onTheStack(4)
	b := inTheFridge(7)
	fmt.Println(a.Dish, b.Dish)
}
