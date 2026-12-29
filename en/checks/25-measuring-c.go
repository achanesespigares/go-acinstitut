// Chapter 25, section 9 (In depth): cgo. It sets up in a temporary folder the program from the section and a
// package with benchmarks, and checks what the text says: the output, that without cgo it doesn't
// compile, that the executable is linked with the C library, and the price of crossing (only the
// comparisons that win by a lot; times change from one machine to another).
package main

import (
	"debug/elf"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const program = `package main

/*
#include <stdlib.h>
#include <string.h>

int tip(int bill) {
	return (bill + 5) / 10;
}

size_t letters(const char *s) {
	return strlen(s);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(C.tip(C.int(95)))
	dish := C.CString("croquetas")
	defer C.free(unsafe.Pointer(dish))
	fmt.Println(C.letters(dish))
}
`

const pkg = `package customs

/*
#include <stdlib.h>
#include <string.h>
int tip(int bill) { return (bill + 5) / 10; }
size_t letters(const char *s) { return strlen(s); }
*/
import "C"

import "unsafe"

func Tip(bill int) int { return (bill + 5) / 10 }

//go:noinline
func TipNotInlined(bill int) int { return (bill + 5) / 10 }

func TipC(bill int) int { return int(C.tip(C.int(bill))) }

func LettersC(s string) int {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	return int(C.letters(cs))
}
`

const benchmarks = `package customs

import "testing"

func BenchmarkGo(b *testing.B) {
	for b.Loop() {
		Tip(95)
	}
}

func BenchmarkGoNotInlined(b *testing.B) {
	for b.Loop() {
		TipNotInlined(95)
	}
}

func BenchmarkC(b *testing.B) {
	for b.Loop() {
		TipC(95)
	}
}

func BenchmarkCText(b *testing.B) {
	for b.Loop() {
		LettersC("croquetas")
	}
}
`

var base string

func run(dir string, env []string, args ...string) (string, error) {
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(append(os.Environ(), "GOPROXY=off"), env...)
	out, err := c.CombinedOutput()
	return string(out), err
}

func main() {
	var err error
	base, err = os.MkdirTemp("", "customs")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	for path, text := range map[string]string{
		"program/go.mod":          "module program\n\ngo 1.27\n",
		"program/main.go":         program,
		"customs/go.mod":          "module customs\n\ngo 1.27\n",
		"customs/customs.go":      pkg,
		"customs/customs_test.go": benchmarks,
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(base, path)), 0o755)
		os.WriteFile(filepath.Join(base, path), []byte(text), 0o644)
	}

	out, err := run("program", []string{"CGO_ENABLED=1"}, "go", "run", ".")
	fmt.Printf("With cgo, go run prints: %q (error: %v)\n", out, err)
	out, _ = run("program", []string{"CGO_ENABLED=0"}, "go", "run", ".")
	fmt.Println("Without cgo:", strings.TrimSpace(strings.ReplaceAll(out, base, "…")))
	run("program", []string{"CGO_ENABLED=1"}, "go", "build", "-o", "customs", ".")
	f, err := elf.Open(filepath.Join(base, "program", "customs"))
	if err != nil {
		panic(err)
	}
	dynamic := false
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			dynamic = true
		}
	}
	libs, _ := f.ImportedLibraries()
	fmt.Println("The executable is linked dynamically:", dynamic, "; with libc:", strings.Contains(strings.Join(libs, " "), "libc.so"))
	f.Close()

	out, err = run("customs", []string{"CGO_ENABLED=1"}, "go", "test", "-run=^$", "-bench", ".", "-benchmem", "-benchtime=0.5s")
	if err != nil {
		fmt.Println(out)
	}
	ns := map[string]float64{}
	bytes := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^Benchmark(\w+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op`).FindAllStringSubmatch(out, -1) {
		ns[m[1]], _ = strconv.ParseFloat(m[2], 64)
		bytes[m[1]] = m[3]
	}
	fmt.Println("\nThe price of crossing (what changes from one machine to another isn't printed):")
	fmt.Println("  calling C takes more than 10 times as long as a Go call:", ns["C"] > 10*ns["GoNotInlined"])
	fmt.Println("  with a string (CString and free) it takes longer than without it:", ns["CText"] > ns["C"])
	fmt.Println("  -benchmem doesn't see C's memory:", bytes["CText"] == "0", bytes["C"] == "0")
}
