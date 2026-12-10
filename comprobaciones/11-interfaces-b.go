package main

import "fmt"

type Cobrable interface {
	Precio() int
}

func main() {
	var c Cobrable = 5
	fmt.Println(c)
}
