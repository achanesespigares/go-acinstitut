package main

import "fmt"

func repartir(r, p int) (mesas, sobran int) {
	fmt.Println(mesas, sobran)
	mesas, sobran = r/p, r%p
	return
}

func sitio(personas int) string {
	if personas <= 2 {
		return "barra"
	} else if personas <= 6 {
		return "mesa"
	} else {
		return "salón"
	}
}

func doblar(raciones int) int {
	return raciones * 2
}

func main() {
	fmt.Println(repartir(10, 3))
	repartir(1, 1)
	fmt.Println(sitio(9))
	raciones := 5
	raciones = doblar(raciones)
	fmt.Println(raciones)
}
