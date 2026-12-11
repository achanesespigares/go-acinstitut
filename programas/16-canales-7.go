package main

import (
	"fmt"
	"time"
)

func cocina(repisa chan string) {
	for _, p := range []string{"caldo", "pan", "vino"} {
		repisa <- p
	}
	close(repisa)
}

func main() {
	repisa := make(chan string, 2)
	go cocina(repisa)
	time.Sleep(time.Second)
	for p := range repisa {
		fmt.Println("sale", p)
		time.Sleep(time.Second)
	}
}
