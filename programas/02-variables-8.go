package main

import "fmt"

func main() {
	total := 10
	{
		total := 5
		total = total + 1
		fmt.Println("dentro:", total)
	}
	fmt.Println("fuera:", total)
}
