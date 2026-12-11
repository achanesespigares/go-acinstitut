package main

import (
	"fmt"
	"time"
)

func cocinar(plato string, segundos int, ventanilla chan string) {
	time.Sleep(time.Duration(segundos) * time.Second)
	ventanilla <- plato
}

func recoge(urgente, normal chan string) string {
	select {
	case p := <-urgente:
		return p
	default:
	}
	select {
	case p := <-urgente:
		return p
	case p := <-normal:
		return p
	}
}

func main() {
	// ejercicio 1
	caliente, fria, postres := make(chan string), make(chan string), make(chan string)
	go cocinar("caldo", 2, caliente)
	go cocinar("ensalada", 1, fria)
	go cocinar("flan", 3, postres)
	for range 3 {
		select {
		case p := <-caliente:
			fmt.Println("de la cocina caliente:", p)
		case p := <-fria:
			fmt.Println("de la cocina fría:", p)
		case p := <-postres:
			fmt.Println("de postres:", p)
		}
	}

	// ejercicios 2 y 3: el caldo de 1 segundo, y con un hueco
	c := make(chan string, 1)
	go cocinar("caldo", 1, c)
	select {
	case p := <-c:
		fmt.Println("sale", p)
	case <-time.After(3 * time.Second):
		fmt.Println("el caldo tarda demasiado: sirvo pan")
	}

	// ejercicio 4
	repisa := make(chan string, 1)
	for _, p := range []string{"caldo", "pan"} {
		select {
		case repisa <- p:
			fmt.Println("dejo", p)
		default:
			fmt.Println("la repisa está llena:", p, "espera")
		}
	}

	// ejercicio 5
	platos := make(chan string)
	go func() {
		for {
			time.Sleep(time.Second)
			platos <- "plato"
		}
	}()
	limite := time.After(3500 * time.Millisecond)
	n := 0
contar:
	for {
		select {
		case <-platos:
			n++
		case <-limite:
			fmt.Println(n)
			break contar
		}
	}

	// ejercicio 8: con los dos listos, siempre urgente
	urgente, normal := make(chan string, 1), make(chan string, 1)
	todas := true
	for range 100 {
		urgente <- "urgente"
		normal <- "normal"
		todas = todas && recoge(urgente, normal) == "urgente"
		<-normal
	}
	fmt.Println(todas)
}
