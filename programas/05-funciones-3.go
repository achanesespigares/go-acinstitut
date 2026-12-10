package main

import "fmt"

func repartir(raciones, porMesa int) (int, int) {
	return raciones / porMesa, raciones % porMesa
}

func main() {
	mesas, sobran := repartir(10, 3)
	fmt.Println(mesas, sobran)
	_, resto := repartir(17, 5)
	fmt.Println(resto)
}
