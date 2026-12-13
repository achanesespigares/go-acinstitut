package main

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

func corte(texto string, i int) int {
	for i < len(texto) && !utf8.RuneStart(texto[i]) {
		i++
	}
	for i < len(texto) {
		r, n := utf8.DecodeRuneInString(texto[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}

func main() {
	texto := "la ñora cabe"
	fmt.Printf("%q %q\n", texto[:4], texto[4:])
	fin := corte(texto, 4)
	fmt.Printf("%q %q\n", texto[:fin], texto[fin:])
}
