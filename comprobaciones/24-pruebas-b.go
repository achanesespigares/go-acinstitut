package main

// Capítulo 24, los ejercicios. Cada uno, en su propio módulo, con go test de verdad. Sin red, con
// una caché propia, y lo que tarda cada cosa cambiado por «…».

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var base string

var tiempos = []struct {
	re *regexp.Regexp
	a  string
}{
	{regexp.MustCompile(`(?m)\t\d+\.\d+s$`), "\t…"},
	{regexp.MustCompile(`\(\d+\.\d+s\)`), "(0.00s)"},
}

func orden(dir string, args ...string) {
	fmt.Printf("$ (en %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off", "GOCACHE="+filepath.Join(base, "cache"))
	out, err := c.CombinedOutput()
	s := string(out)
	for _, t := range tiempos {
		s = t.re.ReplaceAllString(s, t.a)
	}
	fmt.Print(s)
	if err != nil {
		fmt.Println("(falla:", err, ")")
	}
	fmt.Println()
}

// modulo monta un módulo «cocina» con el código y las pruebas que se le dan
func modulo(nombre, codigo, pruebas string) {
	d := filepath.Join(base, nombre)
	os.MkdirAll(d, 0o755)
	os.WriteFile(filepath.Join(d, "go.mod"), []byte("module cocina\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(d, "cocina.go"), []byte(strings.TrimLeft(codigo, "\n")), 0o644)
	os.WriteFile(filepath.Join(d, "cocina_test.go"), []byte(strings.TrimLeft(pruebas, "\n")), 0o644)
}

const codigo = `
package cocina

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func Abrevia(plato string) string {
	if len(plato) <= 3 {
		return plato
	}
	return plato[:3]
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "ejercicios")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	// 1. Errorf dos veces, y Fatalf
	modulo("ejercicio1", codigo, `
package cocina

import "testing"

func TestErrorf(t *testing.T) {
	if Propina(80) != 9 {
		t.Errorf("Propina(80) = %d; quiero 9", Propina(80))
	}
	if Propina(95) != 11 {
		t.Errorf("Propina(95) = %d; quiero 11", Propina(95))
	}
}

func TestFatalf(t *testing.T) {
	if Propina(80) != 9 {
		t.Fatalf("Propina(80) = %d; quiero 9", Propina(80))
	}
	if Propina(95) != 11 {
		t.Errorf("Propina(95) = %d; quiero 11", Propina(95))
	}
}
`)
	orden("ejercicio1", "go", "test")

	// 2 y 4. una tabla para Abrevia, y la cobertura
	modulo("ejercicio2", codigo, `
package cocina

import "testing"

func TestPropina(t *testing.T) {
	if Propina(95) != 10 {
		t.Error("Propina(95)")
	}
}

func TestAbrevia(t *testing.T) {
	casos := []struct{ plato, quiero string }{
		{"pan", "pan"},
		{"croquetas", "cro"},
		{"té", "té"},
	}
	for _, c := range casos {
		t.Run(c.plato, func(t *testing.T) {
			if got := Abrevia(c.plato); got != c.quiero {
				t.Errorf("Abrevia(%q) = %q; quiero %q", c.plato, got, c.quiero)
			}
		})
	}
}
`)
	orden("ejercicio2", "go", "test", "-v")
	orden("ejercicio2", "go", "test", "-cover")

	// 3. qué subpruebas elige -run
	modulo("ejercicio3", codigo, `
package cocina

import "testing"

func TestPropina(t *testing.T) {
	for _, n := range []string{"redonda", "con picos", "cero"} {
		t.Run(n, func(t *testing.T) {})
	}
}
`)
	orden("ejercicio3", "go", "test", "-v", "-run", "TestPropina/c")

	// 5. piña
	modulo("ejercicio5", codigo, `
package cocina

import "testing"

func TestPiña(t *testing.T) {
	if got := Abrevia("piña"); got != "piñ" {
		t.Errorf("Abrevia(%q) = %q; quiero %q", "piña", got, "piñ")
	}
}
`)
	orden("ejercicio5", "go", "test")
	modulo("ejercicio5", `
package cocina

func Abrevia(plato string) string {
	letras := []rune(plato)
	if len(letras) <= 3 {
		return plato
	}
	return string(letras[:3])
}
`, `
package cocina

import "testing"

func TestPiña(t *testing.T) {
	if got := Abrevia("piña"); got != "piñ" {
		t.Errorf("Abrevia(%q) = %q; quiero %q", "piña", got, "piñ")
	}
}
`)
	orden("ejercicio5", "go", "test")

	// 6. un ejemplo para Abrevia
	modulo("ejercicio6", codigo, `
package cocina

import "fmt"

func ExampleAbrevia() {
	fmt.Println(Abrevia("croquetas"))
	fmt.Println(Abrevia("pan"))
	// Output:
	// cro
	// pan
}
`)
	orden("ejercicio6", "go", "test", "-v")

	// 7. la cuenta más grande
	modulo("ejercicio7", codigo, `
package cocina

import (
	"math"
	"testing"
)

func TestGrande(t *testing.T) {
	for _, c := range []int{math.MaxInt - 5, math.MaxInt - 4, math.MaxInt} {
		if p := Propina(c); p < 0 {
			t.Errorf("Propina(%d) = %d", c, p)
		}
	}
}
`)
	orden("ejercicio7", "go", "test")

	// 8. defer y t.Cleanup, cuando la prueba se corta
	modulo("ejercicio8", codigo, `
package cocina

import "testing"

func TestRecoger(t *testing.T) {
	t.Cleanup(func() { t.Log("1: friego") })
	defer func() { t.Log("2: apago el fuego") }()
	t.Cleanup(func() { t.Log("3: recojo la mesa") })
	t.Fatal("se ha quemado")
	t.Log("4: emplato")
}
`)
	orden("ejercicio8", "go", "test")
}
