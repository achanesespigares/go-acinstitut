package main

import "fmt"

type Mesa struct {
	Numero     int
	Comensales int
}

func (m *Mesa) Sentar(n int) {
	m.Comensales += n
}

func (m Mesa) Vaciar() {
	m.Comensales = 0
}

func (m *Mesa) VaciarDeVerdad() {
	m.Comensales = 0
}

func main() {
	// ejercicio 1
	m1 := Mesa{Numero: 7, Comensales: 4}
	fmt.Println(m1)
	// ejercicio 2
	var m Mesa
	fmt.Println(m)
	// ejercicio 3
	a := Mesa{1, 4}
	b := a
	b.Comensales = 6
	fmt.Println(a.Comensales, b.Comensales)
	// ejercicio 4
	mesa3 := Mesa{3, 2}
	mesa3.Sentar(3)
	fmt.Println(mesa3.Comensales)
	// ejercicio 5, y con receptor de puntero
	mesa := Mesa{2, 5}
	mesa.Vaciar()
	fmt.Println(mesa.Comensales)
	mesa.VaciarDeVerdad()
	fmt.Println(mesa.Comensales)
}
