package main

import (
	"fmt"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func main() {
	frase := "¡Él, SEÑOR! Él."
	minusculas := strings.ToLower(frase)
	palabras := strings.FieldsFunc(minusculas, noLetra)
	fmt.Println(len(palabras), palabras)
}
