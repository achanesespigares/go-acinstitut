package main

import "fmt"

func main() {
	price := 10
	price = 12
	dish := "soup"
	fmt.Println(price, dish)
	a, b, c := 1, 2, 3
	a, b, c = b, c, a
	fmt.Println(a, b, c)
	diners := 4
	fmt.Println("Total:", float64(diners)*12.5)
}
