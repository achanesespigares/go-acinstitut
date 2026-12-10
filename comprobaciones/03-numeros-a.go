package main

import "fmt"

func main() {
	cuenta := 5
	cuenta += 2
	cuenta *= 3
	cuenta--
	fmt.Println(cuenta)
	fmt.Println(100/7, 100%7)
	fmt.Println(2+3*4, (2+3)*4, 100/8*8, 100*8/8)
	minutos := 200
	fmt.Println(minutos/60, "h", minutos%60, "min")
}
