package main

import "fmt"

// ejercicio 3: el apartado 5 sin close
func cocina(platos chan string) {
	for _, p := range []string{"caldo", "pan"} {
		platos <- p
	}
}

func main() {
	platos := make(chan string)
	go cocina(platos)
	for p := range platos {
		fmt.Println("sale", p)
	}
}
