package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80}
	cajas = append(cajas, 60)
	cajas = append(cajas, 40)
	fmt.Println(cajas, len(cajas), cap(cajas))
}
