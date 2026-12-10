package main

import "fmt"

func mcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	x := mcd(48, 36)
	fmt.Println(x)
	fmt.Println(mcd(100, 75))
}
