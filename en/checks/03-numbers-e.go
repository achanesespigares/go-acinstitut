package main

import "fmt"

func main() {
	fmt.Println((2-5)%24, ((2-5)%24+24)%24, ((9-5)%24+24)%24, -7/2)
	var a, b uint8 = 200, 100
	sum := a + b
	fmt.Println(sum, sum < a)
	wrong := 0
	for i := 0; i < 256; i++ {
		for j := 0; j < 256; j++ {
			if (uint8(i)+uint8(j) < uint8(i)) != (i+j > 255) {
				wrong++
			}
		}
	}
	fmt.Println("mistakes by the detective:", wrong)
}
