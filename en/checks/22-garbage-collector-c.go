package main

import "runtime"

type Ticket struct {
	Table int
	Dish  string
}

func notify(c *Ticket) {}

// exercise 4: the cleanup receives the same ticket it watches
func main() {
	p := &Ticket{4, "broth"}
	runtime.AddCleanup(p, notify, p)
}
