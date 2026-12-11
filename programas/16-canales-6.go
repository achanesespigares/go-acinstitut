package main

import "fmt"

func main() {
	repisa := make(chan string, 2)
	repisa <- "caldo"
	repisa <- "pan"
	fmt.Println("en la repisa:", len(repisa), "de", cap(repisa))
	fmt.Println("sale", <-repisa)
	repisa <- "vino"
	fmt.Println("sale", <-repisa)
	fmt.Println("sale", <-repisa)
}
