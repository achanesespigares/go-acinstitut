package main

import "fmt"

func main() {
	a, b := 48, 36
	for b != 0 {
		a, b = b, a%b
	}
	fmt.Println("Bandejas:", a)
}
