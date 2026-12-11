package main

// apartado 8: cerrar dos veces
func main() {
	c := make(chan string)
	close(c)
	close(c)
}
