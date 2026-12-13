// Contar las palabras del Quijote: el programa del apartado 4, tal cual.
package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func contar(texto string) map[string]int {
	cuenta := map[string]int{}
	for _, p := range strings.FieldsFunc(strings.ToLower(texto), noLetra) {
		cuenta[p]++
	}
	return cuenta
}

type Par struct {
	Palabra string
	Veces   int
}

func ordenar(cuenta map[string]int) []Par {
	pares := make([]Par, 0, len(cuenta))
	for p, n := range cuenta {
		pares = append(pares, Par{p, n})
	}
	slices.SortFunc(pares, func(a, b Par) int {
		return cmp.Or(cmp.Compare(b.Veces, a.Veces), strings.Compare(a.Palabra, b.Palabra))
	})
	return pares
}

func main() {
	libro, err := os.ReadFile("quijote.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	cuenta := contar(string(libro))
	total := 0
	for _, n := range cuenta {
		total += n
	}
	fmt.Printf("%d palabras, %d distintas\n", total, len(cuenta))
	for _, p := range ordenar(cuenta)[:10] {
		fmt.Printf("%7d %s\n", p.Veces, p.Palabra)
	}
}
