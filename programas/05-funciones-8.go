package main

import "fmt"

func main() {
	mesas := 3
	defer fmt.Println("Mesas al abrir:", mesas)
	mesas = 8
	fmt.Println("Mesas ahora:", mesas)
}
