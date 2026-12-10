package main

import "fmt"

func main() {
	plato := "jamón"
	for i, r := range plato {
		fmt.Println(i, string(r))
	}
}
