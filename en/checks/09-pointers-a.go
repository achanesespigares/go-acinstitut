package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func changePointer(p *int) {
	other := 99
	p = &other
}

func addOne(n *int) {
	*n++
}

func increment(p *int) {
	if p == nil {
		return
	}
	*p++
}

func main() {
	x, y := 1, 2
	swap(&x, &y)
	fmt.Println(x, y)
	z := 1
	p := &z
	q := p
	*q = 5
	fmt.Println(z)
	w := 3
	changePointer(&w)
	fmt.Println(w)
	n := 0
	for range 3 {
		addOne(&n)
	}
	fmt.Println(n)
	increment(nil)
	increment(&n)
	fmt.Println(n)
	r := new(int)
	*r += 3
	fmt.Println(*r)
	sales := []int{120, 95, 80}
	c := &sales[0]
	sales = append(sales, 60)
	*c = 1
	fmt.Println(sales[0], *c)
}
