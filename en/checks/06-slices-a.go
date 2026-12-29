package main

import "fmt"

func average(sales []int) int {
	total := 0
	for _, c := range sales {
		total += c
	}
	return total / len(sales)
}

func best(sales []int) (int, int) {
	pos := 0
	for i, c := range sales {
		if c > sales[pos] {
			pos = i
		}
	}
	return pos, sales[pos]
}

func reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

func another(sales []int) {
	sales = append(sales, 50)
}

func total(sales ...int) int {
	t := 0
	for _, c := range sales {
		t += c
	}
	return t
}

func main() {
	sales := []int{120, 95, 80, 60, 40}
	fmt.Println(average(sales))
	s := make([]int, 2, 5)
	s = append(s, 7)
	fmt.Println(s, len(s), cap(s))
	fmt.Println(best(sales))
	a := [3]int{1, 2, 3}
	b := a
	b[0] = 9
	x := []int{1, 2, 3}
	y := x
	y[0] = 9
	fmt.Println(a, x)
	reverse(sales)
	fmt.Println(sales)
	reverse(sales)
	good := []int{}
	for _, c := range sales {
		if c > 90 {
			good = append(good, c)
		}
	}
	fmt.Println(good)
	three := []int{120, 95, 80}
	another(three)
	fmt.Println(three)
	var m []int
	moves, before := 0, cap(m)
	caps := []int{}
	for i := range 1000 {
		m = append(m, i)
		if cap(m) != before {
			moves++
			before = cap(m)
			caps = append(caps, cap(m))
		}
	}
	fmt.Println(moves, cap(m), caps)
	fmt.Println(total(120, 95, 80), total(sales...))
	reserved := make([]int, 0, 12)
	fmt.Println(len(reserved), cap(reserved), reserved == nil)
	var nothing []int
	fmt.Println(nothing == nil)
	fmt.Println(len("croqueta"), len("jamón"))
}
