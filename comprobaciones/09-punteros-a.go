package main

import "fmt"

func intercambiar(a, b *int) {
	*a, *b = *b, *a
}

func cambiarPuntero(p *int) {
	otro := 99
	p = &otro
}

func sumarUno(n *int) {
	*n++
}

func incrementar(p *int) {
	if p == nil {
		return
	}
	*p++
}

func main() {
	x, y := 1, 2
	intercambiar(&x, &y)
	fmt.Println(x, y)
	z := 1
	p := &z
	q := p
	*q = 5
	fmt.Println(z)
	w := 3
	cambiarPuntero(&w)
	fmt.Println(w)
	n := 0
	for range 3 {
		sumarUno(&n)
	}
	fmt.Println(n)
	incrementar(nil)
	incrementar(&n)
	fmt.Println(n)
	r := new(int)
	*r += 3
	fmt.Println(*r)
	cajas := []int{120, 95, 80}
	c := &cajas[0]
	cajas = append(cajas, 60)
	*c = 1
	fmt.Println(cajas[0], *c)
}
