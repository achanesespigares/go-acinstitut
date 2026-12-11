package main

import (
	"fmt"
	"iter"
	"maps"
)

func aplicar(precios []int, f func(int) int) []int {
	nuevos := make([]int, len(precios))
	for i, p := range precios {
		nuevos[i] = f(p)
	}
	return nuevos
}

func dispensador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func desde(primero int) func() int {
	n := primero - 1
	return func() int {
		n++
		return n
	}
}

func pares(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for p := 2; p <= n; p += 2 {
			if !yield(p) {
				return
			}
		}
	}
}

func main() {
	// ejercicio 1
	fmt.Println(aplicar([]int{1, 2, 3}, func(x int) int { return x * 3 }))
	// ejercicio 2
	carne := dispensador()
	carne()
	otra := carne
	fmt.Println(otra(), carne())
	// ejercicio 3
	total := 0
	suma := func(x int) { total += x }
	suma(5)
	suma(7)
	fmt.Println(total)
	// ejercicio 4
	d := desde(100)
	fmt.Println(d(), d(), d())
	// ejercicio 5
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i * i })
	}
	fmt.Println(fs[0](), fs[1](), fs[2]())
	// ejercicio 6
	for p := range pares(7) {
		fmt.Println(p)
	}
	// ejercicio 8
	carta := map[string]int{"tortilla": 8, "bravas": 6, "pulpo": 14}
	t := 0
	for _, precio := range maps.All(carta) {
		t += precio
	}
	fmt.Println(t)
}
