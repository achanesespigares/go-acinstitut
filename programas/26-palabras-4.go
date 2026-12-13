package main

import (
	"fmt"
	"runtime"
	"strings"
	"unicode"
)

func noLetra(r rune) bool {
	return !unicode.IsLetter(r)
}

func contar(texto string) map[string]int {
	cuenta := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(texto), noLetra) {
		cuenta[p]++
	}
	return cuenta
}

func oficial(pliego string, pliegos chan<- map[string]int) {
	cuenta := contar(pliego)
	pliegos <- cuenta
}

func main() {
	runtime.GOMAXPROCS(1)
	texto := "Sí, no; sí."
	mitad := 4
	pliegos := make(chan map[string]int)
	go oficial(texto[:mitad], pliegos)
	go oficial(texto[mitad:], pliegos)
	total := map[string]int{}
	for range 2 {
		parte := <-pliegos
		for p, n := range parte {
			total[p] += n
		}
	}
	fmt.Println(total)
}
