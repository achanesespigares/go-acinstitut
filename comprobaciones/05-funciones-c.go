package main

import "fmt"

func repartir(raciones, porMesa int) (int, int) {
	return raciones / porMesa, raciones % porMesa
}

func main() {
	x := repartir(10, 3)
	fmt.Println(x)
}
