package main

import "fmt"

func propina(cajas []int) {
	for i := range cajas {
		cajas[i] += 5
	}
}

func main() {
	cajas := []int{120, 95, 80}
	propina(cajas)
	fmt.Println(cajas)
}
