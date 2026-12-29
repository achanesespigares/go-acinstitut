//go:build go1.21

// Before Go 1.22: a single variable for the whole loop. The line above asks for the Go 1.21 rules.
package main

import "fmt"

func main() {
	var alerts []func()
	for _, table := range []int{3, 5, 7} {
		alerts = append(alerts, func() {
			fmt.Println("table", table, "ready")
		})
	}
	for _, alert := range alerts {
		alert()
	}
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i * i })
	}
	fmt.Println(fs[0](), fs[1](), fs[2]())
}
