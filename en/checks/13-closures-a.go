package main

import (
	"fmt"
	"iter"
	"maps"
)

func apply(prices []int, f func(int) int) []int {
	updated := make([]int, len(prices))
	for i, p := range prices {
		updated[i] = f(p)
	}
	return updated
}

func dispenser() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func from(first int) func() int {
	n := first - 1
	return func() int {
		n++
		return n
	}
}

func evens(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for p := 2; p <= n; p += 2 {
			if !yield(p) {
				return
			}
		}
	}
}

func main() {
	// exercise 1
	fmt.Println(apply([]int{1, 2, 3}, func(x int) int { return x * 3 }))
	// exercise 2
	meat := dispenser()
	meat()
	other := meat
	fmt.Println(other(), meat())
	// exercise 3
	total := 0
	sum := func(x int) { total += x }
	sum(5)
	sum(7)
	fmt.Println(total)
	// exercise 4
	d := from(100)
	fmt.Println(d(), d(), d())
	// exercise 5
	var fs []func() int
	for i := 0; i < 3; i++ {
		fs = append(fs, func() int { return i * i })
	}
	fmt.Println(fs[0](), fs[1](), fs[2]())
	// exercise 6
	for p := range evens(7) {
		fmt.Println(p)
	}
	// exercise 8
	menu := map[string]int{"tortilla": 8, "bravas": 6, "octopus": 14}
	t := 0
	for _, price := range maps.All(menu) {
		t += price
	}
	fmt.Println(t)
}
