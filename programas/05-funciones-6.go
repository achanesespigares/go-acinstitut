package main

import "fmt"

func porMesa(caja, mesas int) int {
	defer fmt.Println("Caja cerrada")
	return caja / mesas
}

func main() {
	fmt.Println(porMesa(100, 0))
}
