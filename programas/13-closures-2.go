package main

import "fmt"

func dispensador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	carne := dispensador()
	pescado := dispensador()
	fmt.Println(carne(), carne(), carne())
	fmt.Println(pescado())
}
