package main

// Capítulo 25, ejercicios. Cuentas que no dependen del reloj: cuántas veces se ejecuta cada línea,
// cuántas reservas se hacen y cuántos bytes se copian. Lo que tarda cada cosa no se escribe.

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

var ns = regexp.MustCompile(`\s+[\d.]+ ns/op`)

func orden(dir string, args ...string) string {
	fmt.Printf("$ (en %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off", "GOCACHE="+filepath.Join(base, "cache"))
	out, err := c.CombinedOutput()
	s := string(out)
	if err != nil {
		s += fmt.Sprintf("(falla: %v)\n", err)
	}
	return s
}

// solo las líneas que no cambian: las de las funciones de rendimiento, sin el tiempo, y lo que
// escriben las pruebas
func muestra(s string) {
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, "Benchmark") {
			fmt.Println(" ", ns.ReplaceAllString(l, "\t… ns/op"))
		} else if strings.Contains(l, "llamadas") && !strings.Contains(l, " 0 veces") || strings.Contains(l, "falla") || strings.Contains(l, "FAIL") {
			fmt.Println(" ", strings.TrimSpace(l))
		}
	}
}

const cocina = `
package cocina

import "strings"

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func Abrevia(plato string) string {
	if len(plato) <= 3 {
		return plato
	}
	return plato[:3]
}

func AbreviaLetras(plato string) string {
	letras := []rune(plato)
	if len(letras) <= 3 {
		return plato
	}
	return string(letras[:3])
}

func Ticket(platos []string) string {
	t := ""
	for _, p := range platos {
		t += p + "\n"
	}
	return t
}

func TicketBuilder(platos []string) string {
	var t strings.Builder
	for _, p := range platos {
		t.WriteString(p)
		t.WriteString("\n")
	}
	return t.String()
}
`

// Ejercicio 1: contadores en cada línea, y TestMain para escribirlos al acabar
const ejercicio1 = `
package cocina

import (
	"fmt"
	"os"
	"testing"
)

var prepLoop, llamLoop, prepN, llamN int

func BenchmarkLoop(b *testing.B) {
	cuenta := 95
	prepLoop++
	for b.Loop() {
		Propina(cuenta)
		llamLoop++
	}
}

func BenchmarkN(b *testing.B) {
	cuenta := 95
	prepN++
	for i := 0; i < b.N; i++ {
		Propina(cuenta)
		llamN++
	}
}

func TestMain(m *testing.M) {
	c := m.Run()
	fmt.Printf("llamadas: b.Loop, cuenta := 95 %d veces y Propina %d; b.N, cuenta := 95 %d veces y Propina %d\n", prepLoop, llamLoop, prepN, llamN)
	os.Exit(c)
}
`

// Ejercicios 3 y 5
const ejercicios35 = `
package cocina

import (
	"strconv"
	"testing"
)

func BenchmarkAbreviaPiña(b *testing.B) {
	for b.Loop() {
		Abrevia("piña colada")
	}
}

func BenchmarkAbreviaLetrasPiña(b *testing.B) {
	for b.Loop() {
		AbreviaLetras("piña colada")
	}
}

func BenchmarkTicketReset(b *testing.B) {
	platos := make([]string, 100)
	for i := range platos {
		platos[i] = "plato " + strconv.Itoa(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Ticket(platos)
	}
}

func BenchmarkTicketLoop(b *testing.B) {
	platos := make([]string, 100)
	for i := range platos {
		platos[i] = "plato " + strconv.Itoa(i)
	}
	for b.Loop() {
		Ticket(platos)
	}
}
`

// Ejercicio 2: cuántas veces cambia de array el slice (cada cambio, un array nuevo), sin
// optimizar (como el visualizador) y compilado como siempre (AllocsPerRun)
const ejercicio2 = `
package main

import (
	"fmt"
	"testing"
)

func llena(n int) int {
	var platos []string
	for i := range n {
		platos = append(platos, "plato")
		_ = i
	}
	return cap(platos)
}

func main() {
	var platos []string
	cambios, ultima := 0, 0
	for range 20 {
		platos = append(platos, "plato")
		if cap(platos) != ultima {
			cambios++
			ultima = cap(platos)
		}
	}
	fmt.Println("arrays distintos:", cambios, "capacidad final:", cap(platos))
	fmt.Println("reservas en el montón (AllocsPerRun):", testing.AllocsPerRun(100, func() { llena(20) }))
}
`

var guarda string

func main() {
	var err error
	base, err = os.MkdirTemp("", "medir")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	escribe(map[string]string{
		"cocina/go.mod":       "module cocina\n\ngo 1.27\n",
		"cocina/cocina.go":    cocina,
		"cocina/ej1_test.go":  ejercicio1,
		"cocina/ej35_test.go": ejercicios35,
		"llenar/go.mod":       "module llenar\n\ngo 1.27\n",
		"llenar/main.go":      ejercicio2,
	})

	fmt.Println("Ejercicio 1")
	muestra(orden("cocina", "go", "test", "-run=^$", "-bench", "^Benchmark(Loop|N)$", "-benchtime=5x", "-cpu=1"))

	fmt.Println("\nEjercicio 2")
	sin := orden("llenar", "go", "run", "-gcflags=-N -l", ".")
	fmt.Print(sin)
	fmt.Print(orden("llenar", "go", "run", "."))

	fmt.Println("\nEjercicio 3")
	fmt.Printf("  Abrevia(%q) = %q; AbreviaLetras(%q) = %q\n", "piña colada", "piña colada"[:3], "piña colada", string([]rune("piña colada")[:3]))
	muestra(orden("cocina", "go", "test", "-run=^$", "-bench", "Piña", "-benchmem", "-cpu=1", "-benchtime=1000x"))
	t := map[string]float64{}
	for _, m := range regexp.MustCompile(`(?m)^Benchmark(\S+)\s+\d+\s+([\d.]+) ns/op`).FindAllStringSubmatch(
		orden("cocina", "go", "test", "-run=^$", "-bench", "Piña", "-cpu=1", "-benchtime=0.5s"), -1) {
		t[m[1]], _ = strconv.ParseFloat(m[2], 64)
	}
	fmt.Println("  la de letras tarda más de 10 veces lo que la de bytes:", t["AbreviaLetrasPiña"] > 10*t["AbreviaPiña"])

	fmt.Println("\nEjercicio 4")
	platos := make([]string, 100)
	for i := range platos {
		platos[i] = "plato " + strconv.Itoa(i)
	}
	ticket, copiado := "", 0
	for _, p := range platos {
		ticket += p + "\n"
		copiado += len(ticket)
	}
	fmt.Println("  el ticket final ocupa", len(ticket), "bytes; con += se copian", copiado, "en total, unas", (copiado+len(ticket)/2)/len(ticket), "veces el ticket")
	muestra(orden("cocina", "go", "test", "-run=^$", "-bench", "^BenchmarkTicketLoop$", "-benchmem", "-cpu=1", "-benchtime=1000x"))

	fmt.Println("\nEjercicio 5 (las dos versiones arregladas, con tres vueltas)")
	muestra(orden("cocina", "go", "test", "-run=^$", "-bench", "^BenchmarkTicket(Reset|Loop)$", "-benchtime=3x", "-cpu=1"))

	fmt.Println("\nEjercicio 6")
	builder := testing.AllocsPerRun(100, func() {
		var t strings.Builder
		for _, p := range platos {
			t.WriteString(p)
			t.WriteString("\n")
		}
		guarda = t.String()
	})
	conGrow := testing.AllocsPerRun(100, func() {
		var t strings.Builder
		t.Grow(1000)
		for _, p := range platos {
			t.WriteString(p)
			t.WriteString("\n")
		}
		guarda = t.String()
	})
	fmt.Println("  strings.Builder:", builder, "reservas; con t.Grow(1000):", conGrow)

	fmt.Println("\nEjercicio 8")
	fmt.Println("  con un umbral de 0,05, de cada 100 comparaciones de versiones iguales dan «diferencia», de media:", 100*0.05)
}
