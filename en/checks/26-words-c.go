// Chapter 26, section 9 (In depth): two goroutines that write to the same map without a lock. What
// you get isn't always the same (sometimes Go stops it, sometimes -race sees it first), so all that is printed is whether
// it crashed, and how it can crash.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const program = `package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"unicode"
)

func notLetter(r rune) bool { return !unicode.IsLetter(r) }

func main() {
	book, _ := os.ReadFile(os.Args[1])
	text := string(book)
	counts := map[string]int{}
	var wg sync.WaitGroup
	for _, piece := range []string{text[:1084148], text[1084148:]} {
		wg.Go(func() {
			for p := range strings.FieldsFuncSeq(strings.ToLower(piece), notLetter) {
				counts[p]++ // without a lock
			}
		})
	}
	wg.Wait()
	fmt.Println(len(counts), "different")
}
`

func main() {
	book, err := filepath.Abs("quijote.txt")
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "race")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module race\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(program), 0o644)
	for _, args := range [][]string{{"go", "run", "-race", "."}, {"go", "vet", "."}} {
		c := exec.Command(args[0], append(args[1:], book)...)
		if args[1] == "vet" {
			c = exec.Command(args[0], args[1:]...)
		}
		c.Dir = dir
		c.Env = append(os.Environ(), "GOPROXY=off")
		out, err := c.CombinedOutput()
		s := string(out)
		fmt.Println("$", strings.Join(args, " "))
		if args[1] == "run" {
			fmt.Println("  it ends badly:", err != nil)
			fmt.Println("  it crashes because of the race (WARNING: DATA RACE or concurrent map writes):",
				strings.Contains(s, "WARNING: DATA RACE") || strings.Contains(s, "concurrent map writes"))
		} else {
			fmt.Println("  go vet says nothing:", err == nil && s == "")
		}
	}
}
