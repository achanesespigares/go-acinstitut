package main

import "fmt"

func cocinar(plato string) {
	fmt.Println("listo:", plato)
}

func main() {
	go cocinar("caldo")
	fmt.Println("¡servicio cerrado!")
}
