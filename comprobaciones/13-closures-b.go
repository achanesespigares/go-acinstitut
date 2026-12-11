package main

import "iter"

// ejercicio 7: un iterador que no mira lo que devuelve yield
func tres() iter.Seq[int] {
	return func(yield func(int) bool) {
		yield(1)
		yield(2)
		yield(3)
	}
}

func main() {
	for n := range tres() {
		if n == 2 {
			break
		}
	}
}
