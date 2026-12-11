package main

import "fmt"

func main() {
	hecho := make(chan string)
	hecho <- "caldo"
	fmt.Println(<-hecho)
}
