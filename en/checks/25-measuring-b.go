package main

// Chapter 25, exercises. Counts that don't depend on the clock: how many times each line runs,
// how many allocations are made and how many bytes are copied. How long each thing takes isn't printed.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var base string

func write(files map[string]string) {
	for path, text := range files {
		r := filepath.Join(base, path)
		if err := os.MkdirAll(filepath.Dir(r), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(r, []byte(strings.TrimLeft(text, "\n")), 0o644); err != nil {
			panic(err)
		}
	}
}

var ns = regexp.MustCompile(`\s+[\d.]+ ns/op`)

func command(dir string, args ...string) string {
	fmt.Printf("$ (in %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off", "GOCACHE="+filepath.Join(base, "cache"))
	out, err := c.CombinedOutput()
	s := string(out)
	if err != nil {
		s += fmt.Sprintf("(it fails: %v)\n", err)
	}
	return s
}

// only the lines that don't change: the ones from the benchmarks, without the time, and what
// the tests print
func show(s string) {
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "Benchmark") {
			fmt.Println(" ", ns.ReplaceAllString(l, "\t… ns/op"))
		} else if strings.Contains(l, "calls") && !strings.Contains(l, " 0 times") || strings.Contains(l, "it fails") || strings.Contains(l, "FAIL") {
			fmt.Println(" ", strings.TrimSpace(l))
		}
	}
}

const kitchen = `
package kitchen

import "strings"

func Tip(bill int) int {
	return (bill + 5) / 10
}

func Shorten(dish string) string {
	if len(dish) <= 3 {
		return dish
	}
	return dish[:3]
}

func ShortenLetters(dish string) string {
	letters := []rune(dish)
	if len(letters) <= 3 {
		return dish
	}
	return string(letters[:3])
}

func Receipt(dishes []string) string {
	t := ""
	for _, p := range dishes {
		t += p + "\n"
	}
	return t
}

func ReceiptBuilder(dishes []string) string {
	var t strings.Builder
	for _, p := range dishes {
		t.WriteString(p)
		t.WriteString("\n")
	}
	return t.String()
}
`

// Exercise 1: counters on each line, and TestMain to print them at the end
const exercise1 = `
package kitchen

import (
	"fmt"
	"os"
	"testing"
)

var setupLoop, callsLoop, setupN, callsN int

func BenchmarkLoop(b *testing.B) {
	bill := 95
	setupLoop++
	for b.Loop() {
		Tip(bill)
		callsLoop++
	}
}

func BenchmarkN(b *testing.B) {
	bill := 95
	setupN++
	for i := 0; i < b.N; i++ {
		Tip(bill)
		callsN++
	}
}

func TestMain(m *testing.M) {
	c := m.Run()
	fmt.Printf("calls: b.Loop, bill := 95 %d times and Tip %d; b.N, bill := 95 %d times and Tip %d\n", setupLoop, callsLoop, setupN, callsN)
	os.Exit(c)
}
`

// Exercises 3 and 5
const exercises35 = `
package kitchen

import (
	"strconv"
	"testing"
)

func BenchmarkShortenPiña(b *testing.B) {
	for b.Loop() {
		Shorten("piña colada")
	}
}

func BenchmarkShortenLettersPiña(b *testing.B) {
	for b.Loop() {
		ShortenLetters("piña colada")
	}
}

func BenchmarkReceiptReset(b *testing.B) {
	dishes := make([]string, 100)
	for i := range dishes {
		dishes[i] = "plate " + strconv.Itoa(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Receipt(dishes)
	}
}

func BenchmarkReceiptLoop(b *testing.B) {
	dishes := make([]string, 100)
	for i := range dishes {
		dishes[i] = "plate " + strconv.Itoa(i)
	}
	for b.Loop() {
		Receipt(dishes)
	}
}
`

// Exercise 2: how many times the slice changes arrays (each change, a new array), without
// optimizing (like the viewer) and compiled as usual (AllocsPerRun)
const exercise2 = `
package main

import (
	"fmt"
	"testing"
)

func fill(n int) int {
	var dishes []string
	for i := range n {
		dishes = append(dishes, "dish")
		_ = i
	}
	return cap(dishes)
}

func main() {
	var dishes []string
	changes, last := 0, 0
	for range 20 {
		dishes = append(dishes, "dish")
		if cap(dishes) != last {
			changes++
			last = cap(dishes)
		}
	}
	fmt.Println("different arrays:", changes, "final capacity:", cap(dishes))
	fmt.Println("allocations on the heap (AllocsPerRun):", testing.AllocsPerRun(100, func() { fill(20) }))
}
`

var keep string

func main() {
	var err error
	base, err = os.MkdirTemp("", "measure")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	write(map[string]string{
		"kitchen/go.mod":       "module kitchen\n\ngo 1.27\n",
		"kitchen/kitchen.go":   kitchen,
		"kitchen/ex1_test.go":  exercise1,
		"kitchen/ex35_test.go": exercises35,
		"filling/go.mod":       "module filling\n\ngo 1.27\n",
		"filling/main.go":      exercise2,
	})

	fmt.Println("Exercise 1")
	show(command("kitchen", "go", "test", "-run=^$", "-bench", "^Benchmark(Loop|N)$", "-benchtime=5x", "-cpu=1"))

	fmt.Println("\nExercise 2")
	without := command("filling", "go", "run", "-gcflags=-N -l", ".")
	fmt.Print(without)
	fmt.Print(command("filling", "go", "run", "."))

	fmt.Println("\nExercise 3")
	fmt.Printf("  Shorten(%q) = %q; ShortenLetters(%q) = %q\n", "piña colada", "piña colada"[:3], "piña colada", string([]rune("piña colada")[:3]))
	show(command("kitchen", "go", "test", "-run=^$", "-bench", "Piña", "-benchmem", "-cpu=1", "-benchtime=1000x"))
	t := map[string]float64{}
	for _, m := range regexp.MustCompile(`(?m)^Benchmark(\S+)\s+\d+\s+([\d.]+) ns/op`).FindAllStringSubmatch(
		command("kitchen", "go", "test", "-run=^$", "-bench", "Piña", "-cpu=1", "-benchtime=0.5s"), -1) {
		t[m[1]], _ = strconv.ParseFloat(m[2], 64)
	}
	fmt.Println("  the one with letters takes more than 10 times as long as the one with bytes:", t["ShortenLettersPiña"] > 10*t["ShortenPiña"])

	fmt.Println("\nExercise 4")
	dishes := make([]string, 100)
	for i := range dishes {
		dishes[i] = "plate " + strconv.Itoa(i)
	}
	receipt, copied := "", 0
	for _, p := range dishes {
		receipt += p + "\n"
		copied += len(receipt)
	}
	fmt.Println("  the final receipt takes up", len(receipt), "bytes; with +=,", copied, "are copied in all, about", (copied+len(receipt)/2)/len(receipt), "times the receipt")
	show(command("kitchen", "go", "test", "-run=^$", "-bench", "^BenchmarkReceiptLoop$", "-benchmem", "-cpu=1", "-benchtime=1000x"))

	fmt.Println("\nExercise 5 (the two fixed versions, with three passes)")
	show(command("kitchen", "go", "test", "-run=^$", "-bench", "^BenchmarkReceipt(Reset|Loop)$", "-benchtime=3x", "-cpu=1"))

	fmt.Println("\nExercise 6")
	builder := testing.AllocsPerRun(100, func() {
		var t strings.Builder
		for _, p := range dishes {
			t.WriteString(p)
			t.WriteString("\n")
		}
		keep = t.String()
	})
	withGrow := testing.AllocsPerRun(100, func() {
		var t strings.Builder
		t.Grow(1000)
		for _, p := range dishes {
			t.WriteString(p)
			t.WriteString("\n")
		}
		keep = t.String()
	})
	fmt.Println("  strings.Builder:", builder, "allocations; with t.Grow(1000):", withGrow)

	fmt.Println("\nExercise 8")
	fmt.Println("  with a threshold of 0.05, out of every 100 comparisons of identical versions, the ones that show a “difference” are, on average:", 100*0.05)
}
