package main

import "fmt"

func main() {
	var precios map[string]int
	fmt.Println(precios["bravas"], len(precios))
	precios["bravas"] = 6
	fmt.Println(precios)
}
