package main

import "fmt"

func main() {
	if resto := 17 % 5; resto != 0 {
		fmt.Println("Sobran", resto)
	}
fuera:
	for i := range 3 {
		for j := range 3 {
			if i*j == 2 {
				fmt.Println("fuera con", i, j)
				break fuera
			}
		}
	}
	for i := range 3 {
		switch i {
		case 1:
			break
		}
		fmt.Println("sigue el bucle", i)
	}
	// dar vueltas con un uint8 que nunca pasa de 255: se para a mano, a las 1000
	vueltas := 0
	for i := uint8(0); i <= 255; i++ {
		vueltas++
		if vueltas == 1000 {
			break
		}
	}
	fmt.Println(vueltas)
	personas := 2
	if personas <= 6 {
		fmt.Println("A una mesa")
	} else if personas <= 2 {
		fmt.Println("A la barra")
	}
}
