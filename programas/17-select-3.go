package main

import "fmt"

func mira(repisa chan string) {
	select {
	case p := <-repisa:
		fmt.Println("hay", p)
	default:
		fmt.Println("nada todavía")
	}
}

func main() {
	repisa := make(chan string, 1)
	mira(repisa)
	repisa <- "caldo"
	mira(repisa)
}
