package main

// Chapter 23: two things that don't compile. init can't be called, and a package variable that
// depends on itself (through a function) is a cycle.

import "fmt"

var total = count()

func count() int {
	return total + 1
}

func init() {
	fmt.Println("getting ready")
}

func main() {
	init()
	fmt.Println(total)
}
