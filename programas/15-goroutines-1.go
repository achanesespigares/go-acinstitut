package main

import (
	"fmt"
	"time"
)

func cocinar(plato string) {
	time.Sleep(2 * time.Second)
	fmt.Println("listo:", plato)
}

func main() {
	go cocinar("caldo")
	fmt.Println("¡servicio cerrado!")
}
