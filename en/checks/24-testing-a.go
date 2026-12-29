package main

// Chapter 24. It sets up a real module, “kitchen”, with its code and its tests, and runs the
// go test commands from the chapter. Offline (GOPROXY=off) and without a cache (-count=1 where needed).
// How long each thing takes changes from one run to the next: “…” is written instead.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var base string

var times = []struct {
	re *regexp.Regexp
	a  string
}{
	{regexp.MustCompile(`(?m)\t\d+\.\d+s$`), "\t…"},
	{regexp.MustCompile(`\(\d+\.\d+s\)`), "(0.00s)"},
	{regexp.MustCompile(`(?m)^(fuzz: elapsed: ).*$`), "$1…"},
}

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

func remove(path string) { os.RemoveAll(filepath.Join(base, path)) }

func command(dir string, args ...string) {
	fmt.Printf("$ (in %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	// a cache of its own, empty: that way the first run never says “(cached)”
	c.Env = append(os.Environ(), "GOPROXY=off", "GOCACHE="+filepath.Join(base, "cache"))
	out, err := c.CombinedOutput()
	s := string(out)
	for _, t := range times {
		s = t.re.ReplaceAllString(s, t.a)
	}
	fmt.Print(s)
	if err != nil {
		fmt.Println("(it fails:", err, ")")
	}
	fmt.Println()
}

const tip = `
package kitchen

// Tip returns 10% of the bill, rounded.
func Tip(bill int) int {
	return round(bill, 10)
}

// round divides a by b, rounding to the nearest.
func round(a, b int) int {
	return (a + b/2) / b
}

// Shorten keeps the first three letters of a dish, for the receipt.
func Shorten(dish string) string {
	if len(dish) <= 3 {
		return dish
	}
	return dish[:3]
}
`

const tests = `
package kitchen

import "testing"

func TestTip(t *testing.T) {
	cases := []struct {
		name string
		bill int
		want int
	}{
		{"round", 80, 8},
		{"uneven bill", 95, 10},
		{"zero", 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Tip(c.bill)
			if got != c.want {
				t.Errorf("Tip(%d) = %d; want %d", c.bill, got, c.want)
			}
		})
	}
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "tests")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	write(map[string]string{
		"kitchen/go.mod":      "module kitchen\n\ngo 1.27\n",
		"kitchen/tip.go":      tip,
		"kitchen/tip_test.go": tests,
	})
	// 1. without -v (in the folder, and with ./..., which saves the result), with -v, and just one subtest
	command("kitchen", "go", "test")
	command("kitchen", "go", "test", "./...")
	command("kitchen", "go", "test", "./...")
	command("kitchen", "go", "test", "-count=1", "-v", "-run", "TestTip/uneven_bill")
	// 2. coverage: nobody tests Shorten
	command("kitchen", "go", "test", "-count=1", "-cover")

	// 3. go vet inside go test
	write(map[string]string{"kitchen/vet_test.go": `
package kitchen

import "testing"

func TestVet(t *testing.T) {
	t.Errorf("Tip(80) = %d", "eight")
}
`})
	command("kitchen", "go", "test", "-count=1")
	remove("kitchen/vet_test.go")

	// 4. t.Helper: the line that is printed
	for _, help := range []string{"", "\tt.Helper()\n"} {
		write(map[string]string{"kitchen/helper_test.go": `
package kitchen

import "testing"

func check(t *testing.T, bill, want int) {
` + help + `	if got := Tip(bill); got != want {
		t.Errorf("Tip(%d) = %d; want %d", bill, got, want)
	}
}

func TestHelper(t *testing.T) {
	check(t, 80, 8)
	check(t, 94, 10)
}
`})
		command("kitchen", "go", "test", "-count=1", "-run", "TestHelper")
	}
	remove("kitchen/helper_test.go")

	// 5. an example that is checked, and one that fails
	write(map[string]string{"kitchen/example_test.go": `
package kitchen

import "fmt"

func ExampleTip() {
	fmt.Println(Tip(95))
	// Output: 10
}

func ExampleShorten() {
	fmt.Println(Shorten("croquetas"))
	// Output: croq
}
`})
	command("kitchen", "go", "test", "-count=1", "-run", "Example", "-v")
	remove("kitchen/example_test.go")

	// 6. from outside: package kitchen_test only sees what starts with a capital letter
	write(map[string]string{"kitchen/outside_test.go": `
package kitchen_test

import (
	"testing"

	"kitchen"
)

func TestOutside(t *testing.T) {
	if kitchen.Tip(80) != 8 {
		t.Error("wrong")
	}
	_ = kitchen.round(80, 10)
}
`})
	command("kitchen", "go", "test", "-count=1")
	remove("kitchen/outside_test.go")

	// 7. fuzzing: what the fuzzer found when the chapter was written, saved in testdata, fails
	//    the same way every time with a normal go test
	write(map[string]string{
		"kitchen/fuzz_test.go": `
package kitchen

import (
	"testing"
	"unicode/utf8"
)

func FuzzShorten(f *testing.F) {
	f.Add("croquetas")
	f.Add("egg")
	f.Fuzz(func(t *testing.T, dish string) {
		if !utf8.ValidString(dish) {
			t.Skip()
		}
		if a := Shorten(dish); !utf8.ValidString(a) {
			t.Errorf("Shorten(%q) = %q, which isn't UTF-8", dish, a)
		}
	})
}
`,
	})
	command("kitchen", "go", "test", "-count=1", "-run", "FuzzShorten", "-v")
	write(map[string]string{"kitchen/testdata/fuzz/FuzzShorten/22ebf1f77441e4ec": "go test fuzz v1\nstring(\"00ŋ\")\n"})
	command("kitchen", "go", "test", "-count=1", "-run", "FuzzShorten")
}
