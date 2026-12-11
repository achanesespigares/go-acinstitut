package main

import "fmt"

// ejercicio 1
func doble(n int, r chan int) {
	r <- 2 * n
}

// ejercicio 8
func pelar(entrada <-chan string, salida chan<- string) {
	for v := range entrada {
		salida <- "pelada: " + v
	}
	close(salida)
}

func main() {
	r := make(chan int)
	go doble(21, r)
	fmt.Println(<-r)

	// ejercicio 2
	c := make(chan int, 3)
	c <- 1
	c <- 2
	fmt.Println(len(c), cap(c))
	fmt.Println(<-c, <-c)

	// ejercicio 4, con búfer
	hecho := make(chan string, 1)
	hecho <- "caldo"
	fmt.Println(<-hecho)
	// ejercicio 4, con otra goroutine
	hecho2 := make(chan string)
	go func() { hecho2 <- "caldo" }()
	fmt.Println(<-hecho2)

	// ejercicio 5
	precios := make(chan int)
	for _, p := range []int{8, 6, 12} {
		go func() { precios <- p }()
	}
	total := 0
	for range 3 {
		total += <-precios
	}
	fmt.Println(total)

	// ejercicio 8
	verduras := make(chan string)
	peladas := make(chan string)
	go func() {
		verduras <- "patata"
		verduras <- "zanahoria"
		close(verduras)
	}()
	go pelar(verduras, peladas)
	for v := range peladas {
		fmt.Println(v)
	}
}
