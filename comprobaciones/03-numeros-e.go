package main

import "fmt"

func main() {
	fmt.Println((2-5)%24, ((2-5)%24+24)%24, ((9-5)%24+24)%24, -7/2)
	var a, b uint8 = 200, 100
	suma := a + b
	fmt.Println(suma, suma < a)
	mal := 0
	for i := 0; i < 256; i++ {
		for j := 0; j < 256; j++ {
			if (uint8(i)+uint8(j) < uint8(i)) != (i+j > 255) {
				mal++
			}
		}
	}
	fmt.Println("fallos del detective:", mal)
}
