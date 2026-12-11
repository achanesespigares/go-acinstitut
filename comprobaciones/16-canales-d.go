package main

import "fmt"

// ejercicio 7: un canal nil
func main() {
	var c chan string
	go func() { c <- "caldo" }()
	fmt.Println(<-c)
}
