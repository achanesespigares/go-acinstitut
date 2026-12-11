package main

import "fmt"

func cocina(platos chan string) {
	for _, p := range []string{"caldo", "pan"} {
		platos <- p
	}
	close(platos)
}

func main() {
	platos := make(chan string)
	go cocina(platos)
	for p := range platos {
		fmt.Println("sale", p)
	}
	p, ok := <-platos
	fmt.Printf("%q %v\n", p, ok)
}
