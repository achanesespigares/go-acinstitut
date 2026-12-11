package main

import (
	"fmt"
	"iter"
)

func turnos() iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 1; ; n++ {
			fmt.Println("sale el", n)
			if !yield(n) {
				fmt.Println("el dispensador para")
				return
			}
		}
	}
}

func main() {
	for n := range turnos() {
		if n == 3 {
			break
		}
		fmt.Println("atiendo al", n)
	}
}
