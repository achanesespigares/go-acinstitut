package main

import (
	"cmp"
	"fmt"
	"strconv"
)

func count[T comparable](xs []T, x T) int {
	n := 0
	for _, y := range xs {
		if y == x {
			n++
		}
	}
	return n
}

func largest[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

type Number interface {
	~int | ~int64 | ~float64
}

func sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func transform[T, U any](xs []T, f func(T) U) []U {
	updated := make([]U, len(xs))
	for i, x := range xs {
		updated[i] = f(x)
	}
	return updated
}

type Stack[T any] struct {
	items []T
}

func (p *Stack[T]) Push(x T) {
	p.items = append(p.items, x)
}

func (p *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(p.items) == 0 {
		return zero, false
	}
	x := p.items[len(p.items)-1]
	p.items = p.items[:len(p.items)-1]
	return x, true
}

type Pair[A, B any] struct {
	First  A
	Second B
}

type Billable interface {
	Price() int
}

type Dish struct {
	Name  string
	Euros int
}

func (p Dish) Price() int { return p.Euros }

func total[T Billable](xs []T) int {
	t := 0
	for _, x := range xs {
		t += x.Price()
	}
	return t
}

func main() {
	// exercise 1
	fmt.Println(count([]string{"bread", "wine", "bread"}, "bread"))
	// exercise 2
	fmt.Println(largest([]float64{2.5, 9, 1}))
	// exercise 3, with ~int64 added
	fmt.Println(sum([]int64{1, 2}))
	// exercise 4
	fmt.Println(transform([]int{8, 6}, func(p int) string { return strconv.Itoa(p) + " €" }))
	// exercise 5
	var tables Stack[int]
	tables.Push(4)
	n, ok := tables.Pop()
	m, ok2 := tables.Pop()
	fmt.Println(n, ok, m, ok2)
	// exercise 6
	p := Pair[string, int]{"tortilla", 8}
	fmt.Println(p)
	// exercise 8
	fmt.Println(total([]Dish{{"tortilla", 8}, {"bravas", 6}}))
}
