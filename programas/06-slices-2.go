package main

import "fmt"

func main() {
	cajas := [4]int{120, 95, 80, 60}
	total := 0
	for i := 0; i <= 4; i++ {
		total += cajas[i]
	}
	fmt.Println(total)
}
