package main

import "fmt"

func main() {
	for i := 1; i <= 10; i++ {
		fmt.Println("7 x", i, "=", 7*i)
	}
	suma := 0
	for i := 1; i <= 100; i++ {
		suma += i
	}
	fmt.Println(suma)
}
