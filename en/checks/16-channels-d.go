package main

import "fmt"

// exercise 7: a nil channel
func main() {
	var c chan string
	go func() { c <- "broth" }()
	fmt.Println(<-c)
}
