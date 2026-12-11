package main

import (
	"cmp"
	"fmt"
	"strconv"
)

func cuenta[T comparable](xs []T, x T) int {
	n := 0
	for _, y := range xs {
		if y == x {
			n++
		}
	}
	return n
}

func maximo[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

type Numero interface {
	~int | ~int64 | ~float64
}

func suma[T Numero](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func transformar[T, U any](xs []T, f func(T) U) []U {
	nuevos := make([]U, len(xs))
	for i, x := range xs {
		nuevos[i] = f(x)
	}
	return nuevos
}

type Pila[T any] struct {
	cosas []T
}

func (p *Pila[T]) Pon(x T) {
	p.cosas = append(p.cosas, x)
}

func (p *Pila[T]) Quita() (T, bool) {
	var cero T
	if len(p.cosas) == 0 {
		return cero, false
	}
	x := p.cosas[len(p.cosas)-1]
	p.cosas = p.cosas[:len(p.cosas)-1]
	return x, true
}

type Par[A, B any] struct {
	Primero A
	Segundo B
}

type Cobrable interface {
	Precio() int
}

type Plato struct {
	Nombre string
	Euros  int
}

func (p Plato) Precio() int { return p.Euros }

func total[T Cobrable](xs []T) int {
	t := 0
	for _, x := range xs {
		t += x.Precio()
	}
	return t
}

func main() {
	// ejercicio 1
	fmt.Println(cuenta([]string{"pan", "vino", "pan"}, "pan"))
	// ejercicio 2
	fmt.Println(maximo([]float64{2.5, 9, 1}))
	// ejercicio 3, con ~int64 añadido
	fmt.Println(suma([]int64{1, 2}))
	// ejercicio 4
	fmt.Println(transformar([]int{8, 6}, func(p int) string { return strconv.Itoa(p) + " €" }))
	// ejercicio 5
	var mesas Pila[int]
	mesas.Pon(4)
	n, ok := mesas.Quita()
	m, ok2 := mesas.Quita()
	fmt.Println(n, ok, m, ok2)
	// ejercicio 6
	p := Par[string, int]{"tortilla", 8}
	fmt.Println(p)
	// ejercicio 8
	fmt.Println(total([]Plato{{"tortilla", 8}, {"bravas", 6}}))
}
