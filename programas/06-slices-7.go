package main

import "fmt"

func main() {
	var comandas []int
	for i := range 5 {
		comandas = append(comandas, i)
	}
	fmt.Println(len(comandas), cap(comandas))
}
