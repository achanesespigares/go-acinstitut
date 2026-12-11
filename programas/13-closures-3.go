package main

import "fmt"

func main() {
	presupuesto := 10
	cabe := func(p int) bool {
		return p <= presupuesto
	}
	fmt.Println(cabe(8), cabe(12))
	presupuesto = 15
	fmt.Println(cabe(12))
}
