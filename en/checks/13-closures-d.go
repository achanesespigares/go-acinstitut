package main

import "fmt"

// What Go puts on the heap: the dispenser's n and the budget, which change after
// being stored in a closure. Not the table of each pass: the closure keeps its value.
func dispenser() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	meat := dispenser()
	fmt.Println(meat())
	budget := 10
	fits := func(p int) bool {
		return p <= budget
	}
	budget = 15
	fmt.Println(fits(12))
	var alerts []func()
	for _, table := range []int{3, 5, 7} {
		alerts = append(alerts, func() {
			fmt.Println("table", table, "ready")
		})
	}
	alerts[1]()
}
