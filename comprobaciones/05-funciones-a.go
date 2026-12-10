package main

import "fmt"

func esPar(n int) bool {
	return n%2 == 0
}

func cambiar(mesas int) int {
	mesas = mesas + 1
	return mesas
}

func cuenta(personas, precio int) int {
	return personas * precio
}

func horas(minutos int) (int, int) {
	return minutos / 60, minutos % 60
}

func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func cierre() {
	defer fmt.Println("1")
	defer fmt.Println("2")
	defer fmt.Println("3")
	fmt.Println("Cerrando")
}

func main() {
	fmt.Println(esPar(7), esPar(10))
	mesas := 4
	cambiar(mesas)
	fmt.Println(mesas)
	mesas = cambiar(mesas)
	fmt.Println(mesas)
	fmt.Println(cuenta(4, 15))
	h, m := horas(200)
	fmt.Println(h, m)
	cierre()
	fmt.Println(factorial(5))
	for i := range 3 {
		defer fmt.Println(i)
	}
	fmt.Println("Fuera del bucle")
}
