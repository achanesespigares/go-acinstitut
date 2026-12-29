package main

import "fmt"

func main() {
	count := 5
	count += 2
	count *= 3
	count--
	fmt.Println(count)
	fmt.Println(100/7, 100%7)
	fmt.Println(2+3*4, (2+3)*4, 100/8*8, 100*8/8)
	minutes := 200
	fmt.Println(minutes/60, "h", minutes%60, "min")
}
