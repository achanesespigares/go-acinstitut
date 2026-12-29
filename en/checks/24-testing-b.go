package main

// Chapter 24, the exercises. Each one in its own module, with the real go test. Offline, with
// a cache of its own, and with how long each thing takes replaced by “…”.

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
}

func command(dir string, args ...string) {
	fmt.Printf("$ (in %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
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

// module sets up a “kitchen” module with the code and the tests it is given
func module(name, code, tests string) {
	d := filepath.Join(base, name)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "go.mod"), []byte("module kitchen\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(d, "kitchen.go"), []byte(strings.TrimLeft(code, "\n")), 0o644)
	os.WriteFile(filepath.Join(d, "kitchen_test.go"), []byte(strings.TrimLeft(tests, "\n")), 0o644)
}

const code = `
package kitchen

func Tip(bill int) int {
	return (bill + 5) / 10
}

func Shorten(dish string) string {
	if len(dish) <= 3 {
		return dish
	}
	return dish[:3]
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "exercises")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	// 1. Errorf twice, and Fatalf
	module("exercise1", code, `
package kitchen

import "testing"

func TestErrorf(t *testing.T) {
	if Tip(80) != 9 {
		t.Errorf("Tip(80) = %d; want 9", Tip(80))
	}
	if Tip(95) != 11 {
		t.Errorf("Tip(95) = %d; want 11", Tip(95))
	}
}

func TestFatalf(t *testing.T) {
	if Tip(80) != 9 {
		t.Fatalf("Tip(80) = %d; want 9", Tip(80))
	}
	if Tip(95) != 11 {
		t.Errorf("Tip(95) = %d; want 11", Tip(95))
	}
}
`)
	command("exercise1", "go", "test")

	// 2 and 4. a table for Shorten, and the coverage
	module("exercise2", code, `
package kitchen

import "testing"

func TestTip(t *testing.T) {
	if Tip(95) != 10 {
		t.Error("Tip(95)")
	}
}

func TestShorten(t *testing.T) {
	cases := []struct{ dish, want string }{
		{"egg", "egg"},
		{"croquetas", "cro"},
		{"té", "té"},
	}
	for _, c := range cases {
		t.Run(c.dish, func(t *testing.T) {
			if got := Shorten(c.dish); got != c.want {
				t.Errorf("Shorten(%q) = %q; want %q", c.dish, got, c.want)
			}
		})
	}
}
`)
	command("exercise2", "go", "test", "-v")
	command("exercise2", "go", "test", "-cover")

	// 3. which subtests -run chooses
	module("exercise3", code, `
package kitchen

import "testing"

func TestTip(t *testing.T) {
	for _, n := range []string{"round", "uneven bill", "zero"} {
		t.Run(n, func(t *testing.T) {})
	}
}
`)
	command("exercise3", "go", "test", "-v", "-run", "TestTip/e")

	// 5. piña
	module("exercise5", code, `
package kitchen

import "testing"

func TestPiña(t *testing.T) {
	if got := Shorten("piña"); got != "piñ" {
		t.Errorf("Shorten(%q) = %q; want %q", "piña", got, "piñ")
	}
}
`)
	command("exercise5", "go", "test")
	module("exercise5", `
package kitchen

func Shorten(dish string) string {
	letters := []rune(dish)
	if len(letters) <= 3 {
		return dish
	}
	return string(letters[:3])
}
`, `
package kitchen

import "testing"

func TestPiña(t *testing.T) {
	if got := Shorten("piña"); got != "piñ" {
		t.Errorf("Shorten(%q) = %q; want %q", "piña", got, "piñ")
	}
}
`)
	command("exercise5", "go", "test")

	// 6. an example for Shorten
	module("exercise6", code, `
package kitchen

import "fmt"

func ExampleShorten() {
	fmt.Println(Shorten("croquetas"))
	fmt.Println(Shorten("egg"))
	// Output:
	// cro
	// egg
}
`)
	command("exercise6", "go", "test", "-v")

	// 7. the biggest bill
	module("exercise7", code, `
package kitchen

import (
	"math"
	"testing"
)

func TestBig(t *testing.T) {
	for _, c := range []int{math.MaxInt - 5, math.MaxInt - 4, math.MaxInt} {
		if p := Tip(c); p < 0 {
			t.Errorf("Tip(%d) = %d", c, p)
		}
	}
}
`)
	command("exercise7", "go", "test")

	// 8. defer and t.Cleanup, when the test is cut short
	module("exercise8", code, `
package kitchen

import "testing"

func TestCleanUp(t *testing.T) {
	t.Cleanup(func() { t.Log("1: I wash the dishes") })
	defer func() { t.Log("2: I turn off the heat") }()
	t.Cleanup(func() { t.Log("3: I clear the table") })
	t.Fatal("it's burned")
	t.Log("4: I plate it")
}
`)
	command("exercise8", "go", "test")
}
