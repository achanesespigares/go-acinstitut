package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Chapter 23. It sets up real modules in a separate folder and runs in them the commands from the
// chapter. All of it offline (GOPROXY=off): only packages from the standard library are used.

var base string

func write(files map[string]string) {
	for path, text := range files {
		r := filepath.Join(base, path)
		if err := os.MkdirAll(filepath.Dir(r), 0o755); err != nil {
			panic(err)
		}
		if err := os.WriteFile(r, []byte(strings.TrimLeft(text, "\n")), 0o644); err != nil {
			panic(err)
		}
	}
}

func command(dir string, args ...string) {
	fmt.Printf("$ (in %s) %s\n", dir, strings.Join(args, " "))
	c := exec.Command(args[0], args[1:]...)
	c.Dir = filepath.Join(base, dir)
	c.Env = append(os.Environ(), "GOPROXY=off")
	out, err := c.CombinedOutput()
	fmt.Print(string(out))
	if err != nil {
		fmt.Println("(it fails:", err, ")")
	}
	fmt.Println()
}

func show(path string) {
	b, err := os.ReadFile(filepath.Join(base, path))
	if err != nil {
		panic(err)
	}
	fmt.Printf("--- %s ---\n%s\n", path, b)
}

const kitchen = `
package kitchen

type Dish struct {
	Name     string
	doneness string
}

var served int

func Prepare(name string) Dish {
	served++
	return Dish{Name: name, doneness: "al dente"}
}

func Served() int {
	return served
}
`

func main() {
	var err error
	base, err = os.MkdirTemp("", "modules")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	// 1. go mod init
	os.Mkdir(filepath.Join(base, "restaurant"), 0o755)
	command("restaurant", "go", "mod", "init", "example.com/restaurant")
	show("restaurant/go.mod")

	// 2. two packages
	write(map[string]string{
		"restaurant/kitchen/kitchen.go": kitchen,
		"restaurant/main.go": `
package main

import (
	"fmt"

	"example.com/restaurant/kitchen"
)

func main() {
	p := kitchen.Prepare("risotto")
	kitchen.Prepare("flan")
	fmt.Println(p.Name, kitchen.Served())
}
`})
	command("restaurant", "go", "run", ".")
	command("restaurant", "go", "list", "./...")

	// 3. what starts with a lowercase letter can't be seen from outside
	write(map[string]string{"restaurant/main.go": `
package main

import (
	"fmt"

	"example.com/restaurant/kitchen"
)

func main() {
	p := kitchen.Prepare("risotto")
	fmt.Println(p.doneness)
	fmt.Println(kitchen.served)
}
`})
	command("restaurant", "go", "build", ".")

	// 4. internal
	write(map[string]string{
		"restaurant/internal/recipe/recipe.go": `
package recipe

func Salt() string { return "a pinch" }
`,
		"restaurant/kitchen/salt.go": `
package kitchen

import "example.com/restaurant/internal/recipe"

func Salt() string { return recipe.Salt() }
`,
		"restaurant/main.go": `
package main

import (
	"fmt"

	"example.com/restaurant/kitchen"
)

func main() {
	fmt.Println(kitchen.Salt())
}
`,
		"other/go.mod": `
module example.com/other

go 1.27

require example.com/restaurant v0.0.0

replace example.com/restaurant => ../restaurant
`,
		"other/main.go": `
package main

import (
	"fmt"

	"example.com/restaurant/internal/recipe"
)

func main() {
	fmt.Println(recipe.Salt())
}
`})
	command("restaurant", "go", "run", ".")
	command("other", "go", "build", "-mod=mod", ".")

	// 5. an import cycle
	write(map[string]string{
		"cycle/go.mod": "module cycle\n\ngo 1.27\n",
		"cycle/kitchen/kitchen.go": `
package kitchen

import "cycle/dining"

func Dish() string { return "broth for " + dining.Table() }
`,
		"cycle/dining/dining.go": `
package dining

import "cycle/kitchen"

func Table() string { return "table 4" }

func Order() string { return kitchen.Dish() }
`,
		"cycle/main.go": `
package main

import (
	"fmt"

	"cycle/dining"
)

func main() {
	fmt.Println(dining.Order())
}
`})
	command("cycle", "go", "build", ".")

	// 6. two files in the same package: the order of their init functions
	write(map[string]string{
		"order/go.mod": "module order\n\ngo 1.27\n",
		"order/zeta.go": `
package main

import "fmt"

func init() { fmt.Println("init from zeta.go") }

func main() { fmt.Println("main") }
`,
		"order/alpha.go": `
package main

import "fmt"

func init() { fmt.Println("init from alpha.go") }
`})
	command("order", "go", "run", ".")

	// 7. a go.mod that asks for a newer Go
	write(map[string]string{
		"future/go.mod":  "module future\n\ngo 1.99\n",
		"future/main.go": "package main\n\nfunc main() {}\n",
	})
	c := exec.Command("go", "build", ".")
	c.Dir = filepath.Join(base, "future")
	c.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	out, _ := c.CombinedOutput()
	fmt.Printf("$ (in future) GOTOOLCHAIN=local go build .\n%s\n", out)
}
