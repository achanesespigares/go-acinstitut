package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80, 60, 40}
	tarde := cajas[1:3]
	tarde[0] = 99
	fmt.Println(cajas)
	fmt.Println(tarde, len(tarde), cap(tarde))
}
