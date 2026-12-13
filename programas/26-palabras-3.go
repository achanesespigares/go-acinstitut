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
	cuenta := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(frase), noLetra) {
		cuenta[p]++
	}
	fmt.Println(cuenta)
}
