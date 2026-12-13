package main

// Capítulo 25. Monta el paquete «cocina» del capítulo con sus funciones de rendimiento y comprueba
// lo que el texto dice de las medidas. Los tiempos cambian de una máquina a otra y de una vez a
// otra: no se escriben. Se comprueba lo que no cambia (reservas y bytes por vuelta, lo que dice el
// compilador) y las comparaciones que ganan por mucho («más de 10 veces»).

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

func ejecuta(dir string, args ...string) string {
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off", "GOCACHE="+filepath.Join(base, "cache"))
	out, err := c.CombinedOutput()
	if err != nil {
		fmt.Printf("(falla %s: %v)\n%s\n", strings.Join(args, " "), err, out)
	}
	return string(out)
}

type medida struct {
	ns            float64
	bytes, reserv int
}

var linea = regexp.MustCompile(`(?m)^Benchmark(\w+)\s+\d+\s+([\d.]+) ns/op(?:\s+(\d+) B/op\s+(\d+) allocs/op)?`)

func mide(dir string, args ...string) map[string]medida {
	m := map[string]medida{}
	for _, l := range linea.FindAllStringSubmatch(ejecuta(dir, args...), -1) {
		ns, _ := strconv.ParseFloat(l[2], 64)
		b, _ := strconv.Atoi(l[3])
		r, _ := strconv.Atoi(l[4])
		m[l[1]] = medida{ns, b, r}
	}
	return m
}

const cocina = `
package cocina

import "strings"

// Abrevia, la de bytes (capítulo 24).
func Abrevia(plato string) string {
	if len(plato) <= 3 {
		return plato
	}
	return plato[:3]
}

// AbreviaLetras, la de letras (capítulo 24).
func AbreviaLetras(plato string) string {
	letras := []rune(plato)
	if len(letras) <= 3 {
		return plato
	}
	return string(letras[:3])
}

// SinSitio copia los platos en un slice vacío.
func SinSitio(carta []string) []string {
	var platos []string
	for _, p := range carta {
		platos = append(platos, p)
	}
	return platos
}

// ConSitio reserva antes el sitio que va a hacer falta.
func ConSitio(carta []string) []string {
	platos := make([]string, 0, len(carta))
	for _, p := range carta {
		platos = append(platos, p)
	}
	return platos
}

// Ticket escribe los platos, uno por línea, sumando textos.
func Ticket(platos []string) string {
	t := ""
	for _, p := range platos {
		t += p + "\n"
	}
	return t
}

// TicketBuilder hace lo mismo con strings.Builder.
func TicketBuilder(platos []string) string {
	var t strings.Builder
	for _, p := range platos {
		t.WriteString(p)
		t.WriteString("\n")
	}
	return t.String()
}

// Propina, la de siempre.
func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}
`

const medidas = `
package cocina

import (
	"strconv"
	"testing"
)

func carta(n int) []string {
	c := make([]string, n)
	for i := range c {
		c[i] = "plato " + strconv.Itoa(i)
	}
	return c
}

var sumidero []string
var ticket string

// TestReservas: cuántas reservas hace cada versión, con testing.AllocsPerRun (sin cronómetro)
func TestReservas(t *testing.T) {
	c := carta(100)
	t.Logf("ConSitio %v, Ticket %v, TicketBuilder %v",
		testing.AllocsPerRun(100, func() { sumidero = ConSitio(c) }),
		testing.AllocsPerRun(100, func() { ticket = Ticket(c) }),
		testing.AllocsPerRun(100, func() { ticket = TicketBuilder(c) }))
}

func BenchmarkAbrevia(b *testing.B) {
	for b.Loop() {
		Abrevia("croquetas")
	}
}

func BenchmarkAbreviaLetras(b *testing.B) {
	for b.Loop() {
		AbreviaLetras("croquetas")
	}
}

func BenchmarkSinSitio(b *testing.B) {
	c := carta(100)
	for b.Loop() {
		SinSitio(c)
	}
}

func BenchmarkConSitio(b *testing.B) {
	c := carta(100)
	for b.Loop() {
		ConSitio(c)
	}
}

func BenchmarkTicket(b *testing.B) {
	c := carta(100)
	for b.Loop() {
		Ticket(c)
	}
}

func BenchmarkTicketBuilder(b *testing.B) {
	c := carta(100)
	for b.Loop() {
		TicketBuilder(c)
	}
}

func BenchmarkPropinaLoop(b *testing.B) {
	cuenta := 95
	for b.Loop() {
		Propina(cuenta)
	}
}

func BenchmarkPropinaN(b *testing.B) {
	cuenta := 95
	for i := 0; i < b.N; i++ {
		Propina(cuenta)
	}
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "medir")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	escribe(map[string]string{
		"cocina/go.mod":         "module cocina\n\ngo 1.27\n",
		"cocina/cocina.go":      cocina,
		"cocina/cocina_test.go": medidas,
	})

	// 1. Reservas y bytes por vuelta (apartados 5 y 6): con un número fijo de vueltas
	m := mide("cocina", "go", "test", "-run=^$", "-bench", ".", "-benchmem", "-cpu=1", "-benchtime=2000x")
	fmt.Println("Reservas y bytes por vuelta (go test -bench . -benchmem):")
	for _, n := range []string{"Abrevia", "AbreviaLetras", "ConSitio", "Ticket", "TicketBuilder"} {
		fmt.Printf("  %-14s %6d B/op  %4d allocs/op\n", n, m[n].bytes, m[n].reserv)
	}
	// SinSitio: la capacidad se dobla hasta 128 (8 reservas), pero según cómo se compile las
	// primeras caben en un hueco de la pila (capítulo 6) y la media sale un poco por debajo
	s := m["SinSitio"]
	fmt.Println("  SinSitio hace entre 6 y 8 reservas por vuelta:", s.reserv >= 6 && s.reserv <= 8)
	fmt.Println("  SinSitio pide más del doble de bytes que ConSitio:", s.bytes > 2*m["ConSitio"].bytes)

	r := regexp.MustCompile(`ConSitio .*`).FindString(ejecuta("cocina", "go", "test", "-run=TestReservas", "-v", "-count=1"))
	fmt.Println("\nReservas con testing.AllocsPerRun(100, …):\n ", r)

	// 2. Quién gana, y por mucho: con el tiempo de verdad (medio segundo cada una)
	t := mide("cocina", "go", "test", "-run=^$", "-bench", "Abrevia|Sitio|Ticket", "-cpu=1", "-benchtime=0.5s")
	fmt.Println("\nComparaciones (lo que cambia de una máquina a otra no se escribe):")
	fmt.Println("  AbreviaLetras tarda más de 10 veces lo que Abrevia:", t["AbreviaLetras"].ns > 10*t["Abrevia"].ns)
	fmt.Println("  SinSitio tarda más de 1,5 veces lo que ConSitio:", t["SinSitio"].ns > 1.5*t["ConSitio"].ns)
	fmt.Println("  Ticket con += tarda más de 5 veces lo que TicketBuilder:", t["Ticket"].ns > 5*t["TicketBuilder"].ns)

	// 3. El compilador mete Propina en los dos bucles (apartado 8)
	out := ejecuta("cocina", "go", "test", "-run=^$", "-bench", "Propina", "-benchtime=1x", "-gcflags=-m")
	fmt.Println("\ngo test -gcflags=-m (solo las líneas de Propina en las funciones de rendimiento):")
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "cocina_test.go") && strings.Contains(l, "Propina") && strings.Contains(l, "inlining call") {
			fmt.Println(" ", l)
		}
	}
	out = ejecuta("cocina", "go", "build", "-gcflags=-m", ".")
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "rune") || strings.Contains(l, "letras") {
			fmt.Println(" ", l)
		}
	}

	// 4. El perfil del Ticket con += (apartado 7): casi todo es runtime.concatstrings
	ejecuta("cocina", "go", "test", "-run=^$", "-bench", "^BenchmarkTicket$", "-cpu=1", "-benchtime=1s", "-cpuprofile", "cpu.out")
	perfil := ejecuta("cocina", "go", "tool", "pprof", "-top", "-nodecount=40", "cpu.out")
	cum := regexp.MustCompile(`(?m)\s([\d.]+)%\s+runtime\.concatstrings$`).FindStringSubmatch(perfil)
	gc := regexp.MustCompile(`(?m)runtime\.(scanobject|scanObject|gcDrain|sweep|\(\*sweepLocked\)\.sweep|scanblock)$`).MatchString(perfil)
	if cum != nil {
		c, _ := strconv.ParseFloat(cum[1], 64)
		fmt.Println("\nPerfil del Ticket con +=:")
		fmt.Println("  runtime.concatstrings está en más del 90 % de las muestras (cum):", c > 90)
		fmt.Println("  aparece el recolector entre las 40 primeras:", gc)
	} else {
		fmt.Println("\nPerfil: no sale runtime.concatstrings\n", perfil)
	}
}
