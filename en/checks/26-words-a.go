// Counting the words in Don Quixote: the program from section 4, as it is.
package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

func notLetter(r rune) bool {
	return !unicode.IsLetter(r)
}

func countWords(text string) map[string]int {
	counts := map[string]int{}
	for _, p := range strings.FieldsFunc(strings.ToLower(text), notLetter) {
		counts[p]++
	}
	return counts
}

type Pair struct {
	Word  string
	Times int
}

func sortWords(counts map[string]int) []Pair {
	pairs := make([]Pair, 0, len(counts))
	for p, n := range counts {
		pairs = append(pairs, Pair{p, n})
	}
	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Or(cmp.Compare(b.Times, a.Times), strings.Compare(a.Word, b.Word))
	})
	return pairs
}

func main() {
	book, err := os.ReadFile("quijote.txt")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	counts := countWords(string(book))
	total := 0
	for _, n := range counts {
		total += n
	}
	fmt.Printf("%d words, %d different\n", total, len(counts))
	for _, p := range sortWords(counts)[:10] {
		fmt.Printf("%7d %s\n", p.Times, p.Word)
	}
}
