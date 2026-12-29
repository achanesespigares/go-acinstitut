package main

import "fmt"

func main() {
	fmt.Println(float64(7+8+8)/3, (7+8+8)/3)
	a, b, c := 7, 8, 8
	fmt.Println(float64(a+b+c) / 3)
	var x uint8 = 250
	x += 10
	var y int8 = 100
	y += 100
	fmt.Println(x, y)
	var z int8 = -1
	fmt.Println(uint8(z))
}
