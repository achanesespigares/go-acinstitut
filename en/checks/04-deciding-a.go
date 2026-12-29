package main

import "fmt"

func main() {
	n := 7
	if n%2 == 0 {
		fmt.Println("even")
	} else {
		fmt.Println("odd")
	}
	a, b, c, d, e := 0, 0, 0, 0, 0
	for i := 0; i < 5; i++ {
		a++
	}
	for i := 0; i <= 5; i++ {
		b++
	}
	for range 5 {
		c++
	}
	for i := 10; i > 0; i -= 3 {
		d++
	}
	for i := 5; i < 5; i++ {
		e++
	}
	fmt.Println(a, b, c, d, e)
	for table := range 5 {
		fmt.Print(table, " ")
	}
	fmt.Println()
}
