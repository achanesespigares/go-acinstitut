package main

import "fmt"

// exercise 3: int64 isn't in Number
type Number interface {
	~int | ~float64
}

func sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(sum([]int64{1, 2}))
}
