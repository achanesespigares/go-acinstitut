package main

import "fmt"

func main() {
	coffee := 1.1
	fmt.Println(coffee * 3)
	cents := 110
	total := cents * 3
	fmt.Println(total/100, "euros and", total%100, "cents")
}
