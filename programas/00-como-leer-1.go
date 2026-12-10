package main

import (
	"fmt"
	"time"
)

func cocina(platos chan string) {
	for _, p := range []string{"sopa", "pasta", "fruta"} {
		time.Sleep(time.Second)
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
}
