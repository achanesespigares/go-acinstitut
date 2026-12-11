package main

import (
	"fmt"
	"time"
)

// ejercicio 7, en décimas de segundo: un plato cada décima, 5 platos; reloj de 2 décimas
const d = 100 * time.Millisecond

func cocina(platos chan string) {
	for range 5 {
		time.Sleep(d)
		platos <- "plato"
	}
}

func versionA() time.Duration {
	platos := make(chan string)
	go cocina(platos)
	t := time.Now()
	for {
		select {
		case <-platos:
		case <-time.After(2 * d):
			return time.Since(t).Round(d)
		}
	}
}

func versionB() time.Duration {
	platos := make(chan string)
	go cocina(platos)
	t := time.Now()
	limite := time.After(2 * d)
	for {
		select {
		case <-platos:
		case <-limite:
			return time.Since(t).Round(d)
		}
	}
}

func main() {
	fmt.Println("A:", versionA())
	fmt.Println("B:", versionB())
}
