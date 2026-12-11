package main

import "fmt"

func maximo[T any](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	fmt.Println(maximo([]int{8, 6, 12}))
}
