package main

// exercise 6
func main() {
	c := make(chan string, 1)
	close(c)
	c <- "broth"
}
