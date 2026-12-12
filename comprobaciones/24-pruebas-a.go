package main

// Capítulo 24. Monta un módulo de verdad, «cocina», con su código y sus pruebas, y ejecuta las
// órdenes de go test del capítulo. Sin red (GOPROXY=off) y sin caché (-count=1 donde hace falta).
// Lo que tarda cada cosa cambia de una vez a otra: se escribe «…».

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
	{regexp.MustCompile(`(?m)^(fuzz: elapsed: ).*$`), "$1…"},
}

func escribe(archivos map[string]string) {
	for ruta, texto := range archivos {
		r := filepath.Join(base, ruta)
		if err := os.MkdirAll(filepath.Dir(r), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(r, []byte(strings.TrimLeft(texto, "\n")), 0o644); err != nil {
			panic(err)
		}
	}
}

func borra(ruta string) { os.RemoveAll(filepath.Join(base, ruta)) }

func orden(dir string, args ...string) {
	fmt.Printf("$ (en %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	// una caché propia y vacía: así la primera vez nunca sale «(cached)»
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

const propina = `
package cocina

// Propina devuelve el 10 % de la cuenta, redondeado.
func Propina(cuenta int) int {
	return redondea(cuenta, 10)
}

// redondea divide a entre b, redondeando al más cercano.
func redondea(a, b int) int {
	return (a + b/2) / b
}

// Abrevia deja las tres primeras letras de un plato, para el ticket.
func Abrevia(plato string) string {
	if len(plato) <= 3 {
		return plato
	}
	return plato[:3]
}
`

const pruebas = `
package cocina

import "testing"

func TestPropina(t *testing.T) {
	casos := []struct {
		nombre string
		cuenta int
		quiero int
	}{
		{"redonda", 80, 8},
		{"con picos", 95, 10},
		{"cero", 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := Propina(c.cuenta)
			if got != c.quiero {
				t.Errorf("Propina(%d) = %d; quiero %d", c.cuenta, got, c.quiero)
			}
		})
	}
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "pruebas")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	escribe(map[string]string{
		"cocina/go.mod":          "module cocina\n\ngo 1.27\n",
		"cocina/propina.go":      propina,
		"cocina/propina_test.go": pruebas,
	})
	// 1. sin -v (en la carpeta, y con ./..., que guarda el resultado), con -v, y solo una subprueba
	orden("cocina", "go", "test")
	orden("cocina", "go", "test", "./...")
	orden("cocina", "go", "test", "./...")
	orden("cocina", "go", "test", "-count=1", "-v", "-run", "TestPropina/con_picos")
	// 2. cobertura: Abrevia no la prueba nadie
	orden("cocina", "go", "test", "-count=1", "-cover")

	// 3. go vet dentro de go test
	escribe(map[string]string{"cocina/vet_test.go": `
package cocina

import "testing"

func TestVet(t *testing.T) {
	t.Errorf("Propina(80) = %d", "ocho")
}
`})
	orden("cocina", "go", "test", "-count=1")
	borra("cocina/vet_test.go")

	// 4. t.Helper: la línea que se escribe
	for _, ayuda := range []string{"", "\tt.Helper()\n"} {
		escribe(map[string]string{"cocina/ayuda_test.go": `
package cocina

import "testing"

func comprueba(t *testing.T, cuenta, quiero int) {
` + ayuda + `	if got := Propina(cuenta); got != quiero {
		t.Errorf("Propina(%d) = %d; quiero %d", cuenta, got, quiero)
	}
}

func TestAyuda(t *testing.T) {
	comprueba(t, 80, 8)
	comprueba(t, 94, 10)
}
`})
		orden("cocina", "go", "test", "-count=1", "-run", "TestAyuda")
	}
	borra("cocina/ayuda_test.go")

	// 5. un ejemplo que se comprueba, y uno que falla
	escribe(map[string]string{"cocina/ejemplo_test.go": `
package cocina

import "fmt"

func ExamplePropina() {
	fmt.Println(Propina(95))
	// Output: 10
}

func ExampleAbrevia() {
	fmt.Println(Abrevia("croquetas"))
	// Output: croq
}
`})
	orden("cocina", "go", "test", "-count=1", "-run", "Example", "-v")
	borra("cocina/ejemplo_test.go")

	// 6. por fuera: package cocina_test solo ve lo que empieza con mayúscula
	escribe(map[string]string{"cocina/fuera_test.go": `
package cocina_test

import (
	"testing"

	"cocina"
)

func TestFuera(t *testing.T) {
	if cocina.Propina(80) != 8 {
		t.Error("mal")
	}
	_ = cocina.redondea(80, 10)
}
`})
	orden("cocina", "go", "test", "-count=1")
	borra("cocina/fuera_test.go")

	// 7. fuzzing: lo que encontró el fuzzer al escribir el capítulo, guardado en testdata, falla
	//    siempre igual con un go test normal
	escribe(map[string]string{
		"cocina/fuzz_test.go": `
package cocina

import (
	"testing"
	"unicode/utf8"
)

func FuzzAbrevia(f *testing.F) {
	f.Add("croquetas")
	f.Add("pan")
	f.Fuzz(func(t *testing.T, plato string) {
		if !utf8.ValidString(plato) {
			t.Skip()
		}
		if a := Abrevia(plato); !utf8.ValidString(a) {
			t.Errorf("Abrevia(%q) = %q, que no es UTF-8", plato, a)
		}
	})
}
`,
	})
	orden("cocina", "go", "test", "-count=1", "-run", "FuzzAbrevia", "-v")
	escribe(map[string]string{"cocina/testdata/fuzz/FuzzAbrevia/22ebf1f77441e4ec": "go test fuzz v1\nstring(\"00ŋ\")\n"})
	orden("cocina", "go", "test", "-count=1", "-run", "FuzzAbrevia")
}
