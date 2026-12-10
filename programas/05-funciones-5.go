package main

import "fmt"

func servicio() {
	fmt.Println("Abrir")
	defer fmt.Println("Cerrar la puerta")
	defer fmt.Println("Apagar los fogones")
	fmt.Println("Servir")
}

func main() {
	servicio()
	fmt.Println("Fin")
}
