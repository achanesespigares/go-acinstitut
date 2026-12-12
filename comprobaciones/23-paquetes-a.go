package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Capítulo 23. Monta módulos de verdad en una carpeta aparte y ejecuta en ellos las órdenes del
// capítulo. Todo sin red (GOPROXY=off): solo se usan los paquetes de la biblioteca estándar.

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

func muestra(ruta string) {
	b, err := os.ReadFile(filepath.Join(base, ruta))
	if err != nil {
		panic(err)
	}
	fmt.Printf("--- %s ---\n%s\n", ruta, b)
}

const cocina = `
package cocina

type Plato struct {
	Nombre string
	punto  string
}

var servidos int

func Preparar(nombre string) Plato {
	servidos++
	return Plato{Nombre: nombre, punto: "al dente"}
}

func Servidos() int {
	return servidos
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "modulos")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	// 1. go mod init
	os.Mkdir(filepath.Join(base, "restaurante"), 0o755)
	orden("restaurante", "go", "mod", "init", "ejemplo.com/restaurante")
	muestra("restaurante/go.mod")

	// 2. dos paquetes
	escribe(map[string]string{
		"restaurante/cocina/cocina.go": cocina,
		"restaurante/main.go": `
package main

import (
	"fmt"

	"ejemplo.com/restaurante/cocina"
)

func main() {
	p := cocina.Preparar("risotto")
	cocina.Preparar("flan")
	fmt.Println(p.Nombre, cocina.Servidos())
}
`})
	orden("restaurante", "go", "run", ".")
	orden("restaurante", "go", "list", "./...")

	// 3. lo que empieza con minúscula no se ve desde fuera
	escribe(map[string]string{"restaurante/main.go": `
package main

import (
	"fmt"

	"ejemplo.com/restaurante/cocina"
)

func main() {
	p := cocina.Preparar("risotto")
	fmt.Println(p.punto)
	fmt.Println(cocina.servidos)
}
`})
	orden("restaurante", "go", "build", ".")

	// 4. internal
	escribe(map[string]string{
		"restaurante/internal/receta/receta.go": `
package receta

func Sal() string { return "una pizca" }
`,
		"restaurante/cocina/sal.go": `
package cocina

import "ejemplo.com/restaurante/internal/receta"

func Sal() string { return receta.Sal() }
`,
		"restaurante/main.go": `
package main

import (
	"fmt"

	"ejemplo.com/restaurante/cocina"
)

func main() {
	fmt.Println(cocina.Sal())
}
`,
		"otro/go.mod": `
module ejemplo.com/otro

go 1.27

require ejemplo.com/restaurante v0.0.0

replace ejemplo.com/restaurante => ../restaurante
`,
		"otro/main.go": `
package main

import (
	"fmt"

	"ejemplo.com/restaurante/internal/receta"
)

func main() {
	fmt.Println(receta.Sal())
}
`})
	orden("restaurante", "go", "run", ".")
	orden("otro", "go", "build", "-mod=mod", ".")

	// 5. un ciclo de importaciones
	escribe(map[string]string{
		"ciclo/go.mod": "module ciclo\n\ngo 1.27\n",
		"ciclo/cocina/cocina.go": `
package cocina

import "ciclo/sala"

func Plato() string { return "caldo para " + sala.Mesa() }
`,
		"ciclo/sala/sala.go": `
package sala

import "ciclo/cocina"

func Mesa() string { return "la 4" }

func Pide() string { return cocina.Plato() }
`,
		"ciclo/main.go": `
package main

import (
	"fmt"

	"ciclo/sala"
)

func main() {
	fmt.Println(sala.Pide())
}
`})
	orden("ciclo", "go", "build", ".")

	// 6. dos archivos del mismo paquete: el orden de sus init
	escribe(map[string]string{
		"orden/go.mod": "module orden\n\ngo 1.27\n",
		"orden/zeta.go": `
package main

import "fmt"

func init() { fmt.Println("init de zeta.go") }

func main() { fmt.Println("main") }
`,
		"orden/alfa.go": `
package main

import "fmt"

func init() { fmt.Println("init de alfa.go") }
`})
	orden("orden", "go", "run", ".")

	// 7. un go.mod que pide un Go más nuevo
	escribe(map[string]string{
		"futuro/go.mod":  "module futuro\n\ngo 1.99\n",
		"futuro/main.go": "package main\n\nfunc main() {}\n",
	})
	c := exec.Command("go", "build", ".")
	c.Dir = filepath.Join(base, "futuro")
	c.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	out, _ := c.CombinedOutput()
	fmt.Printf("$ (en futuro) GOTOOLCHAIN=local go build .\n%s\n", out)
}
