// Chapter 26: the counter with an iterator and with sheets (sections 5 to 9) over the whole book, the
// data for the exercises and the measurements. Times change from one machine to another: only the
// comparisons that win by a lot are printed.
package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"
)

func notLetter(r rune) bool {
	return !unicode.IsLetter(r)
}

// the version from section 4, with the whole list
func countList(text string) map[string]int {
	counts := map[string]int{}
	for _, p := range strings.FieldsFunc(strings.ToLower(text), notLetter) {
		counts[p]++
	}
	return counts
}

// the one from section 5, with the iterator
func countWords(text string) map[string]int {
	counts := map[string]int{}
	for p := range strings.FieldsFuncSeq(strings.ToLower(text), notLetter) {
		counts[p]++
	}
	return counts
}

// section 8: where you can cut without splitting a letter or a word
func cut(text string, i int) int {
	for i < len(text) && !utf8.RuneStart(text[i]) {
		i++
	}
	for i < len(text) {
		r, n := utf8.DecodeRuneInString(text[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}

// section 6: k sheets, each one in its own goroutine
func countIn(text string, k int) map[string]int {
	sheets := make(chan map[string]int)
	start := 0
	for j := 1; j <= k; j++ {
		end := len(text)
		if j < k {
			end = cut(text, max(start, j*len(text)/k))
		}
		go func(piece string) { sheets <- countWords(piece) }(text[start:end])
		start = end
	}
	total := map[string]int{}
	for range k {
		for p, n := range <-sheets {
			total[p] += n
		}
	}
	return total
}

// section 9 (In depth): a single map for everyone, with a lock
func countLocked(text string, k int) map[string]int {
	counts := map[string]int{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	start := 0
	for j := 1; j <= k; j++ {
		end := len(text)
		if j < k {
			end = cut(text, max(start, j*len(text)/k))
		}
		piece := text[start:end]
		wg.Go(func() {
			for p := range strings.FieldsFuncSeq(strings.ToLower(piece), notLetter) {
				mu.Lock()
				counts[p]++
				mu.Unlock()
			}
		})
		start = end
	}
	wg.Wait()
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

func summary(counts map[string]int) string {
	total := 0
	for _, n := range counts {
		total += n
	}
	return fmt.Sprintf("%d words, %d different", total, len(counts))
}

func same(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for p, n := range a {
		if b[p] != n {
			return false
		}
	}
	return true
}

func main() {
	book, err := os.ReadFile("quijote.txt")
	if err != nil {
		panic(err)
	}
	text := string(book)
	one := countList(text)
	fmt.Println("With the list:", summary(one))
	fmt.Println("With the iterator, the same:", same(one, countWords(text)))
	for _, k := range []int{1, 2, 3, 4, 8} {
		fmt.Printf("With %d sheets, the same: %v\n", k, same(one, countIn(text, k)))
	}
	fmt.Println("With one map and a lock, the same:", same(one, countLocked(text, 2)))

	// section 8: the exact middle and the good cut
	m := len(text) / 2
	fmt.Println("\nThe book:", len(text), "bytes; the middle,", m, "; the good cut,", cut(text, m))
	fmt.Printf("Around the middle: %q | %q\n", text[m-10:m], text[m:m+10])
	bad := countWords(text[:m])
	for p, n := range countWords(text[m:]) {
		bad[p] += n
	}
	fmt.Println("Cutting at the exact middle:", summary(bad), "; c:", bad["c"]-one["c"], "extra, aber:", bad["aber"]-one["aber"], "extra")
	c1 := cut(text, len(text)/3)
	fmt.Println("With 3 sheets: one third,", len(text)/3, "→ cut at", c1, "; two thirds,", 2*len(text)/3, "→ cut at", cut(text, max(c1, 2*len(text)/3)))

	// exercises
	fmt.Println("\nExercise 2:", one["quijote"], one["sancho"], one["dulcinea"], one["rocinante"], one["go"])
	once, longest := 0, ""
	for p, n := range one {
		if n == 1 {
			once++
		}
		lp, ll := utf8.RuneCountInString(p), utf8.RuneCountInString(longest)
		if lp > ll || lp == ll && p < longest {
			longest = p
		}
	}
	fmt.Println("Exercise 3: they appear once,", once, "; the longest one,", longest, utf8.RuneCountInString(longest), "letters,", len(longest), "bytes")
	o := sortWords(one)
	fmt.Print("Exercise 5 (Zipf), place × times:")
	for _, i := range []int{1, 2, 10, 100, 1000} {
		fmt.Printf(" %d·%d(%s)=%d", i, o[i-1].Times, o[i-1].Word, i*o[i-1].Times)
	}
	fmt.Println()
	f := "la ñora cabe"
	c6 := withoutRuneStart(f, 4)
	six := countWords(f[:c6])
	for p, n := range countWords(f[c6:]) {
		six[p] += n
	}
	fmt.Printf("Exercise 6: without RuneStart, the cut of %q at 4 lands on %d: %q | %q, and what is counted is %v\n", f, c6, f[:c6], f[c6:], six)

	// measurements (how long it really takes changes; only the ones that win by a lot are compared)
	measure := func(f func()) testing.BenchmarkResult {
		return testing.Benchmark(func(b *testing.B) {
			for b.Loop() {
				f()
			}
		})
	}
	list := measure(func() { countList(text) })
	iter := measure(func() { countWords(text) })
	two := measure(func() { countIn(text, 2) })
	locked := measure(func() { countLocked(text, 2) })
	fmt.Println("\nMeasurements:")
	fmt.Println("  the list asks for more than 5 times as much memory as the iterator:", list.AllocedBytesPerOp() > 5*iter.AllocedBytesPerOp())
	fmt.Println("  the list asks for more than 20 MB per pass:", list.AllocedBytesPerOp() > 20<<20)
	fmt.Println("  the iterator takes less time than the list:", iter.NsPerOp() < list.NsPerOp())
	fmt.Println("  two sheets take less time than one:", two.NsPerOp() < iter.NsPerOp())
	fmt.Println("  one map with a lock and two goroutines takes longer than two sheets:", locked.NsPerOp() > two.NsPerOp())
}

// the cut from exercise 6, without the first loop
func withoutRuneStart(text string, i int) int {
	for i < len(text) {
		r, n := utf8.DecodeRuneInString(text[i:])
		if !unicode.IsLetter(r) {
			return i
		}
		i += n
	}
	return i
}
