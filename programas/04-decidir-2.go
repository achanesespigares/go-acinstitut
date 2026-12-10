package main

import "fmt"

func main() {
	personas := 2
	if personas <= 2 {
		fmt.Println("A la barra")
	} else if personas <= 6 {
		fmt.Println("A una mesa")
	} else {
		fmt.Println("Al salón")
	}
}
