package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80}
	total := 0
	for i, c := range cajas {
		fmt.Println("Mesa", i, ":", c)
		total += c
	}
	fmt.Println("Total:", total, "en", len(cajas), "mesas")
}
