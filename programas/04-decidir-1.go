package main

import "fmt"

func main() {
	caja := 100
	mesas := 0
	if mesas > 0 {
		fmt.Println("Por mesa:", caja/mesas)
	} else {
		fmt.Println("No ha venido nadie")
	}
}
