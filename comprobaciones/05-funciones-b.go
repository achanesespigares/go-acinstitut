package main

import "fmt"

func contar(n int) int {
	return contar(n + 1)
}

func main() {
	fmt.Println(contar(1))
}
