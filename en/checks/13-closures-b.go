package main

import "iter"

// exercise 7: an iterator that doesn't look at what yield returns
func three() iter.Seq[int] {
	return func(yield func(int) bool) {
		yield(1)
		yield(2)
		yield(3)
	}
}

func main() {
	for n := range three() {
		if n == 2 {
			break
		}
	}
}
