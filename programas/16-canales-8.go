package main

import "fmt"

func cocina(platos chan<- string) {
	platos <- "caldo"
	fmt.Println(<-platos)
}

func main() {
	platos := make(chan string, 1)
	cocina(platos)
}
