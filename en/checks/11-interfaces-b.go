package main

import "fmt"

type Billable interface {
	Price() int
}

func main() {
	var c Billable = 5
	fmt.Println(c)
}
