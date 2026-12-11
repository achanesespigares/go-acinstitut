package main

import "fmt"

func traer(verduras ...string) <-chan string {
	sale := make(chan string)
	go func() {
		for _, v := range verduras {
			sale <- v
		}
		close(sale)
	}()
	return sale
}

func pelar(entra <-chan string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			pelada := v + " pelada"
			sale <- pelada
		}
		close(sale)
	}()
	return sale
}

func cortar(entra <-chan string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			cortada := v + " y cortada"
			sale <- cortada
		}
		close(sale)
	}()
	return sale
}

func main() {
	for v := range cortar(pelar(traer("patata", "zanahoria"))) {
		fmt.Println(v)
	}
}
