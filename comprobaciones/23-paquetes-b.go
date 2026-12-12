package main

// Capítulo 23, los ejercicios. Cada programa va en su propio módulo, en una carpeta aparte, porque
// varios llevan sus propias func init() y sus variables del paquete. Sin red (GOPROXY=off).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

func orden(dir string, args ...string) {
	fmt.Printf("$ (en %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off")
	out, err := c.CombinedOutput()
	fmt.Print(string(out))
	if err != nil {
		fmt.Println("(falla:", err, ")")
	}
	fmt.Println()
}

// programa monta un módulo de un solo archivo y lo ejecuta
func programa(nombre, codigo string) {
	escribe(map[string]string{nombre + "/go.mod": "module " + nombre + "\n\ngo 1.27\n", nombre + "/main.go": codigo})
	orden(nombre, "go", "run", ".")
}

func main() {
	var err error
	base, err = os.MkdirTemp("", "ejercicios")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	programa("ejercicio1", `
package main

import "fmt"

var total = precio * raciones
var precio = 3
var raciones = contar()

func contar() int {
	fmt.Println("contar: precio ya vale", precio)
	return 4
}

func main() {
	fmt.Println(total, precio, raciones)
}
`)

	programa("ejercicio2", `
package main

import "fmt"

var platos = []string{"sopa"}

func init() {
	platos = append(platos, "guiso")
}

func main() {
	fmt.Println(platos)
}

func init() {
	platos = append(platos, "flan")
}
`)

	// ejercicio 3: un tipo en minúscula que sale de una función en mayúscula
	escribe(map[string]string{
		"ejercicio3/go.mod": "module ejemplo.com/sala\n\ngo 1.27\n",
		"ejercicio3/cocina/cocina.go": `
package cocina

type comanda struct {
	Mesa  int
	notas string
}

func Nueva(mesa int) comanda {
	return comanda{Mesa: mesa}
}
`,
		"ejercicio3/main.go": `
package main

import (
	"fmt"

	"ejemplo.com/sala/cocina"
)

func main() {
	c := cocina.Nueva(4)
	fmt.Println(c.Mesa)
}
`})
	orden("ejercicio3", "go", "run", ".")
	escribe(map[string]string{"ejercicio3/main.go": `
package main

import (
	"fmt"

	"ejemplo.com/sala/cocina"
)

func main() {
	var c cocina.comanda
	fmt.Println(c.Mesa)
}
`})
	orden("ejercicio3", "go", "build", ".")

	programa("ejercicio4", `
package main

import "fmt"

var servidos int

func servir(plato string) {
	fmt.Println("sale", plato)
	servidos++
}

func main() {
	servir("sopa")
	servidos = 10
	servir("guiso")
	fmt.Println("servidos:", servidos)
}
`)

	// ejercicio 5: la ruta de cada paquete, y quién puede importar internal
	escribe(map[string]string{
		"cafe/go.mod":                         "module ejemplo.com/cafe\n\ngo 1.27\n",
		"cafe/molinillo/molinillo.go":         "package molinillo\n\nfunc Moler() string { return \"molido\" }\n",
		"cafe/internal/precios/precios.go":    "package precios\n\nfunc Cortado() int { return 150 }\n",
		"cafe/barra/barra.go":                 "package barra\n\nimport \"ejemplo.com/cafe/internal/precios\"\n\nfunc Cobra() int { return precios.Cortado() }\n",
		"cafe/main.go":                        "package main\n\nimport (\n\t\"fmt\"\n\n\t\"ejemplo.com/cafe/barra\"\n\t\"ejemplo.com/cafe/molinillo\"\n)\n\nfunc main() {\n\tfmt.Println(molinillo.Moler(), barra.Cobra())\n}\n",
	})
	orden("cafe", "go", "list", "./...")
	orden("cafe", "go", "run", ".")

	programa("ejercicio8", `
package main

import (
	"fmt"
	"sync"
)

var carta = sync.OnceValue(func() []string {
	fmt.Println("cargo la carta")
	return []string{"sopa", "guiso"}
})

func main() {
	fmt.Println("abre la cocina")
	fmt.Println(len(carta()), len(carta()))
}
`)
}
