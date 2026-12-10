package main

import "fmt"

func main() {
	const n = 7
	m := 7
	fmt.Println(n/2.0, m/2.0)
	const enorme = 1 << 100
	fmt.Println(enorme >> 98)
}
