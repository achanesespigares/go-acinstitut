package main

import "fmt"

var servidos int

func servir(plato string) {
	fmt.Println("sale", plato)
	servidos++
}

func main() {
	servir("sopa")
	servidos := 10
	servir("guiso")
	fmt.Println("servidos:", servidos)
}
