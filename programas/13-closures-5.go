package main

import (
	"fmt"
	"iter"
)

func cuentaAtras(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for i := range cuentaAtras(3) {
		fmt.Println(i)
	}
	fmt.Println("¡servido!")
}
