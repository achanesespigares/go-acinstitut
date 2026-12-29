package main

// section 8: closing twice
func main() {
	c := make(chan string)
	close(c)
	close(c)
}
