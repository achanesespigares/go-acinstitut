package main

import "fmt"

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

func main() {
	var platos Pila[string]
	platos.Pon("hondo")
	platos.Pon("llano")
	fmt.Println(platos.Quita())
	fmt.Println(platos.Quita())
	fmt.Println(platos.Quita())
}
