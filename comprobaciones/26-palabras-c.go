// Capítulo 26, apartado 9 (A fondo): dos goroutines que escriben en el mismo mapa sin candado. Lo que
// sale no es siempre igual (a veces lo para Go, a veces lo ve antes -race), así que solo se escribe si
// se ha roto, y cómo puede romperse.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const programa = `package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"unicode"
)

func noLetra(r rune) bool { return !unicode.IsLetter(r) }

func main() {
	libro, _ := os.ReadFile(os.Args[1])
	texto := string(libro)
	cuenta := map[string]int{}
	var wg sync.WaitGroup
	for _, trozo := range []string{texto[:1084148], texto[1084148:]} {
		wg.Go(func() {
			for p := range strings.FieldsFuncSeq(strings.ToLower(trozo), noLetra) {
				cuenta[p]++ // sin candado
			}
		})
	}
	wg.Wait()
	fmt.Println(len(cuenta), "distintas")
}
`

func main() {
	libro, err := filepath.Abs("quijote.txt")
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "carrera")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module carrera\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(programa), 0o644)
	for _, args := range [][]string{{"go", "run", "-race", "."}, {"go", "vet", "."}} {
		c := exec.Command(args[0], append(args[1:], libro)...)
		if args[1] == "vet" {
			c = exec.Command(args[0], args[1:]...)
		}
		c.Dir = dir
		c.Env = append(os.Environ(), "GOPROXY=off")
		out, err := c.CombinedOutput()
		s := string(out)
		fmt.Println("$", strings.Join(args, " "))
		if args[1] == "run" {
			fmt.Println("  acaba mal:", err != nil)
			fmt.Println("  se rompe por la carrera (WARNING: DATA RACE o concurrent map writes):",
				strings.Contains(s, "WARNING: DATA RACE") || strings.Contains(s, "concurrent map writes"))
		} else {
			fmt.Println("  go vet no dice nada:", err == nil && s == "")
		}
	}
}
