package main

import "fmt"

func media(cajas []int) int {
	total := 0
	for _, c := range cajas {
		total += c
	}
	return total / len(cajas)
}

func mejor(cajas []int) (int, int) {
	pos := 0
	for i, c := range cajas {
		if c > cajas[pos] {
			pos = i
		}
	}
	return pos, cajas[pos]
}

func invertir(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func otra(cajas []int) {
	cajas = append(cajas, 50)
}

func total(cajas ...int) int {
	t := 0
	for _, c := range cajas {
		t += c
	}
	return t
}

func main() {
	cajas := []int{120, 95, 80, 60, 40}
	fmt.Println(media(cajas))
	s := make([]int, 2, 5)
	s = append(s, 7)
	fmt.Println(s, len(s), cap(s))
	fmt.Println(mejor(cajas))
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 9
	x := []int{1, 2, 3}
	y := x
	y[0] = 9
	fmt.Println(a, x)
	invertir(cajas)
	fmt.Println(cajas)
	invertir(cajas)
	buenas := []int{}
	for _, c := range cajas {
		if c > 90 {
			buenas = append(buenas, c)
		}
	}
	fmt.Println(buenas)
	tres := []int{120, 95, 80}
	otra(tres)
	fmt.Println(tres)
	var m []int
	mudanzas, antes := 0, cap(m)
	caps := []int{}
	for i := range 1000 {
		m = append(m, i)
		if cap(m) != antes {
			mudanzas++
			antes = cap(m)
			caps = append(caps, cap(m))
		}
	}
	fmt.Println(mudanzas, cap(m), caps)
	fmt.Println(total(120, 95, 80), total(cajas...))
	reserva := make([]int, 0, 12)
	fmt.Println(len(reserva), cap(reserva), reserva == nil)
	var nada []int
	fmt.Println(nada == nil)
	fmt.Println(len("croqueta"), len("jamón"))
}
