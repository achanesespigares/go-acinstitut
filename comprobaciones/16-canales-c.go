package main

// ejercicio 6
func main() {
	c := make(chan string, 1)
	close(c)
	c <- "caldo"
}
