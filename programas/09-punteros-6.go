package main

import "fmt"

func main() {
	cajas := []int{120, 95, 80}
	p := &cajas[0]
	cajas = append(cajas, 60)
	*p = 1
	fmt.Println(cajas[0], *p)
}
