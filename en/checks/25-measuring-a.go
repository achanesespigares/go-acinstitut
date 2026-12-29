package main

// Chapter 25. It sets up the chapter's “kitchen” package with its benchmarks and checks
// what the text says about the measurements. Times change from one machine to another and from one run
// to the next: they aren't printed. What is checked is what doesn't change (allocations and bytes per pass, what the
// compiler says) and the comparisons that win by a lot (“more than 10 times”).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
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

func run(dir string, args ...string) string {
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off", "GOCACHE="+filepath.Join(base, "cache"))
	out, err := c.CombinedOutput()
	if err != nil {
		fmt.Printf("(%s fails: %v)\n%s\n", strings.Join(args, " "), err, out)
	}
	return string(out)
}

type measurement struct {
	ns            float64
	bytes, allocs int
}

var line = regexp.MustCompile(`(?m)^Benchmark(\w+)\s+\d+\s+([\d.]+) ns/op(?:\s+(\d+) B/op\s+(\d+) allocs/op)?`)

func measure(dir string, args ...string) map[string]measurement {
	m := map[string]measurement{}
	for _, l := range line.FindAllStringSubmatch(run(dir, args...), -1) {
		ns, _ := strconv.ParseFloat(l[2], 64)
		b, _ := strconv.Atoi(l[3])
		r, _ := strconv.Atoi(l[4])
		m[l[1]] = measurement{ns, b, r}
	}
	return m
}

const kitchen = `
package kitchen

import "strings"

// Shorten, the one with bytes (chapter 24).
func Shorten(dish string) string {
	if len(dish) <= 3 {
		return dish
	}
	return dish[:3]
}

// ShortenLetters, the one with letters (chapter 24).
func ShortenLetters(dish string) string {
	letters := []rune(dish)
	if len(letters) <= 3 {
		return dish
	}
	return string(letters[:3])
}

// WithoutRoom copies the dishes into an empty slice.
func WithoutRoom(menu []string) []string {
	var dishes []string
	for _, p := range menu {
		dishes = append(dishes, p)
	}
	return dishes
}

// WithRoom allocates in advance the room it is going to need.
func WithRoom(menu []string) []string {
	dishes := make([]string, 0, len(menu))
	for _, p := range menu {
		dishes = append(dishes, p)
	}
	return dishes
}

// Receipt writes the dishes, one per line, by adding strings.
func Receipt(dishes []string) string {
	t := ""
	for _, p := range dishes {
		t += p + "\n"
	}
	return t
}

// ReceiptBuilder does the same with strings.Builder.
func ReceiptBuilder(dishes []string) string {
	var t strings.Builder
	for _, p := range dishes {
		t.WriteString(p)
		t.WriteString("\n")
	}
	return t.String()
}

// Tip, the usual one.
func Tip(bill int) int {
	return (bill + 5) / 10
}
`

const benchmarks = `
package kitchen

import (
	"strconv"
	"testing"
)

func menu(n int) []string {
	c := make([]string, n)
	for i := range c {
		c[i] = "plate " + strconv.Itoa(i)
	}
	return c
}

var sink []string
var receipt string

// TestAllocs: how many allocations each version makes, with testing.AllocsPerRun (without a stopwatch)
func TestAllocs(t *testing.T) {
	c := menu(100)
	t.Logf("WithRoom %v, Receipt %v, ReceiptBuilder %v",
		testing.AllocsPerRun(100, func() { sink = WithRoom(c) }),
		testing.AllocsPerRun(100, func() { receipt = Receipt(c) }),
		testing.AllocsPerRun(100, func() { receipt = ReceiptBuilder(c) }))
}

func BenchmarkShorten(b *testing.B) {
	for b.Loop() {
		Shorten("croquetas")
	}
}

func BenchmarkShortenLetters(b *testing.B) {
	for b.Loop() {
		ShortenLetters("croquetas")
	}
}

func BenchmarkWithoutRoom(b *testing.B) {
	c := menu(100)
	for b.Loop() {
		WithoutRoom(c)
	}
}

func BenchmarkWithRoom(b *testing.B) {
	c := menu(100)
	for b.Loop() {
		WithRoom(c)
	}
}

func BenchmarkReceipt(b *testing.B) {
	c := menu(100)
	for b.Loop() {
		Receipt(c)
	}
}

func BenchmarkReceiptBuilder(b *testing.B) {
	c := menu(100)
	for b.Loop() {
		ReceiptBuilder(c)
	}
}

func BenchmarkTipLoop(b *testing.B) {
	bill := 95
	for b.Loop() {
		Tip(bill)
	}
}

func BenchmarkTipN(b *testing.B) {
	bill := 95
	for i := 0; i < b.N; i++ {
		Tip(bill)
	}
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "measure")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	write(map[string]string{
		"kitchen/go.mod":          "module kitchen\n\ngo 1.27\n",
		"kitchen/kitchen.go":      kitchen,
		"kitchen/kitchen_test.go": benchmarks,
	})

	// 1. Allocations and bytes per pass (sections 5 and 6): with a fixed number of passes
	m := measure("kitchen", "go", "test", "-run=^$", "-bench", ".", "-benchmem", "-cpu=1", "-benchtime=2000x")
	fmt.Println("Allocations and bytes per pass (go test -bench . -benchmem):")
	for _, n := range []string{"Shorten", "ShortenLetters", "WithRoom", "Receipt", "ReceiptBuilder"} {
		fmt.Printf("  %-14s %6d B/op  %4d allocs/op\n", n, m[n].bytes, m[n].allocs)
	}
	// WithoutRoom: the capacity doubles up to 128 (8 allocations), but depending on how it is compiled the
	// first ones fit in a gap on the stack (chapter 6) and the average is a little lower
	s := m["WithoutRoom"]
	fmt.Println("  WithoutRoom makes between 6 and 8 allocations per pass:", s.allocs >= 6 && s.allocs <= 8)
	fmt.Println("  WithoutRoom asks for more than twice as many bytes as WithRoom:", s.bytes > 2*m["WithRoom"].bytes)

	r := regexp.MustCompile(`WithRoom .*`).FindString(run("kitchen", "go", "test", "-run=TestAllocs", "-v", "-count=1"))
	fmt.Println("\nAllocations with testing.AllocsPerRun(100, …):\n ", r)

	// 2. Who wins, and by a lot: with real time (half a second each)
	t := measure("kitchen", "go", "test", "-run=^$", "-bench", "Shorten|Room|Receipt", "-cpu=1", "-benchtime=0.5s")
	fmt.Println("\nComparisons (what changes from one machine to another isn't printed):")
	fmt.Println("  ShortenLetters takes more than 10 times as long as Shorten:", t["ShortenLetters"].ns > 10*t["Shorten"].ns)
	fmt.Println("  WithoutRoom takes more than 1.5 times as long as WithRoom:", t["WithoutRoom"].ns > 1.5*t["WithRoom"].ns)
	fmt.Println("  Receipt with += takes more than 5 times as long as ReceiptBuilder:", t["Receipt"].ns > 5*t["ReceiptBuilder"].ns)

	// 3. The compiler puts Tip inside both loops (section 8)
	out := run("kitchen", "go", "test", "-run=^$", "-bench", "Tip", "-benchtime=1x", "-gcflags=-m")
	fmt.Println("\ngo test -gcflags=-m (only the lines about Tip in the benchmarks):")
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "kitchen_test.go") && strings.Contains(l, "Tip") && strings.Contains(l, "inlining call") {
			fmt.Println(" ", l)
		}
	}
	out = run("kitchen", "go", "build", "-gcflags=-m", ".")
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "rune") || strings.Contains(l, "letters") {
			fmt.Println(" ", l)
		}
	}

	// 4. The profile of the Receipt with += (section 7): almost all of it is runtime.concatstrings
	run("kitchen", "go", "test", "-run=^$", "-bench", "^BenchmarkReceipt$", "-cpu=1", "-benchtime=1s", "-cpuprofile", "cpu.out")
	profile := run("kitchen", "go", "tool", "pprof", "-top", "-nodecount=40", "cpu.out")
	cum := regexp.MustCompile(`(?m)\s([\d.]+)%\s+runtime\.concatstrings$`).FindStringSubmatch(profile)
	gc := regexp.MustCompile(`(?m)runtime\.(scanobject|scanObject|gcDrain|sweep|\(\*sweepLocked\)\.sweep|scanblock)$`).MatchString(profile)
	if cum != nil {
		c, _ := strconv.ParseFloat(cum[1], 64)
		fmt.Println("\nProfile of the Receipt with +=:")
		fmt.Println("  runtime.concatstrings is in more than 90% of the samples (cum):", c > 90)
		fmt.Println("  the collector appears among the top 40:", gc)
	} else {
		fmt.Println("\nProfile: runtime.concatstrings doesn't appear\n", profile)
	}
}
