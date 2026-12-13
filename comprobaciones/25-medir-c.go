// Capítulo 25, apartado 9 (A fondo): cgo. Monta en una carpeta temporal el programa del apartado y un
// paquete con funciones de rendimiento, y comprueba lo que dice el texto: la salida, que sin cgo no se
// compila, que el ejecutable queda enlazado con la biblioteca de C, y el precio de cruzar (solo las
// comparaciones que ganan por mucho; los tiempos cambian de una máquina a otra).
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

const programa = `package main

/*
#include <stdlib.h>
#include <string.h>

int propina(int cuenta) {
	return (cuenta + 5) / 10;
}

size_t letras(const char *s) {
	return strlen(s);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(C.propina(C.int(95)))
	plato := C.CString("croquetas")
	defer C.free(unsafe.Pointer(plato))
	fmt.Println(C.letras(plato))
}
`

const paquete = `package aduana

/*
#include <stdlib.h>
#include <string.h>
int propina(int cuenta) { return (cuenta + 5) / 10; }
size_t letras(const char *s) { return strlen(s); }
*/
import "C"

import "unsafe"

func Propina(cuenta int) int { return (cuenta + 5) / 10 }

//go:noinline
func PropinaSinMeter(cuenta int) int { return (cuenta + 5) / 10 }

func PropinaC(cuenta int) int { return int(C.propina(C.int(cuenta))) }

func LetrasC(s string) int {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	return int(C.letras(cs))
}
`

const medidas = `package aduana

import "testing"

func BenchmarkGo(b *testing.B) {
	for b.Loop() {
		Propina(95)
	}
}

func BenchmarkGoSinMeter(b *testing.B) {
	for b.Loop() {
		PropinaSinMeter(95)
	}
}

func BenchmarkC(b *testing.B) {
	for b.Loop() {
		PropinaC(95)
	}
}

func BenchmarkCTexto(b *testing.B) {
	for b.Loop() {
		LetrasC("croquetas")
	}
}
`

var base string

func ejecuta(dir string, env []string, args ...string) (string, error) {
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(append(os.Environ(), "GOPROXY=off"), env...)
	out, err := c.CombinedOutput()
	return string(out), err
}

func main() {
	var err error
	base, err = os.MkdirTemp("", "aduana")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)
	for ruta, texto := range map[string]string{
		"programa/go.mod":       "module programa\n\ngo 1.27\n",
		"programa/main.go":      programa,
		"aduana/go.mod":         "module aduana\n\ngo 1.27\n",
		"aduana/aduana.go":      paquete,
		"aduana/aduana_test.go": medidas,
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(base, ruta)), 0o755)
		os.WriteFile(filepath.Join(base, ruta), []byte(texto), 0o644)
	}

	out, err := ejecuta("programa", []string{"CGO_ENABLED=1"}, "go", "run", ".")
	fmt.Printf("Con cgo, go run escribe: %q (error: %v)\n", out, err)
	out, _ = ejecuta("programa", []string{"CGO_ENABLED=0"}, "go", "run", ".")
	fmt.Println("Sin cgo:", strings.TrimSpace(strings.ReplaceAll(out, base, "…")))
	ejecuta("programa", []string{"CGO_ENABLED=1"}, "go", "build", "-o", "aduana", ".")
	f, err := elf.Open(filepath.Join(base, "programa", "aduana"))
	if err != nil {
		panic(err)
	}
	dinamico := false
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			dinamico = true
		}
	}
	libs, _ := f.ImportedLibraries()
	fmt.Println("El ejecutable se enlaza de forma dinámica:", dinamico, "; con libc:", strings.Contains(strings.Join(libs, " "), "libc.so"))
	f.Close()

	out, err = ejecuta("aduana", []string{"CGO_ENABLED=1"}, "go", "test", "-run=^$", "-bench", ".", "-benchmem", "-benchtime=0.5s")
	if err != nil {
		fmt.Println(out)
	}
	ns := map[string]float64{}
	bytes := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^Benchmark(\w+)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op`).FindAllStringSubmatch(out, -1) {
		ns[m[1]], _ = strconv.ParseFloat(m[2], 64)
		bytes[m[1]] = m[3]
	}
	fmt.Println("\nEl precio de cruzar (lo que cambia de una máquina a otra no se escribe):")
	fmt.Println("  llamar a C tarda más de 10 veces lo que una llamada de Go:", ns["C"] > 10*ns["GoSinMeter"])
	fmt.Println("  con un texto (CString y free) tarda más que sin él:", ns["CTexto"] > ns["C"])
	fmt.Println("  -benchmem no ve la memoria de C:", bytes["CTexto"] == "0", bytes["C"] == "0")
}
