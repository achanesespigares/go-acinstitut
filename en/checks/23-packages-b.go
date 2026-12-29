package main

// Chapter 23, the exercises. Each program goes in its own module, in a separate folder, because
// several have their own func init() and their package variables. Offline (GOPROXY=off).

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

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

// program sets up a module with a single file and runs it
func program(name, code string) {
	write(map[string]string{name + "/go.mod": "module " + name + "\n\ngo 1.27\n", name + "/main.go": code})
	command(name, "go", "run", ".")
}

func main() {
	var err error
	base, err = os.MkdirTemp("", "exercises")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	program("exercise1", `
package main

import "fmt"

var total = price * servings
var price = 3
var servings = count()

func count() int {
	fmt.Println("count: price is already", price)
	return 4
}

func main() {
	fmt.Println(total, price, servings)
}
`)

	program("exercise2", `
package main

import "fmt"

var dishes = []string{"soup"}

func init() {
	dishes = append(dishes, "stew")
}

func main() {
	fmt.Println(dishes)
}

func init() {
	dishes = append(dishes, "flan")
}
`)

	// exercise 3: a lowercase type that comes out of an uppercase function
	write(map[string]string{
		"exercise3/go.mod": "module example.com/dining\n\ngo 1.27\n",
		"exercise3/kitchen/kitchen.go": `
package kitchen

type ticket struct {
	Table int
	notes string
}

func New(table int) ticket {
	return ticket{Table: table}
}
`,
		"exercise3/main.go": `
package main

import (
	"fmt"

	"example.com/dining/kitchen"
)

func main() {
	c := kitchen.New(4)
	fmt.Println(c.Table)
}
`})
	command("exercise3", "go", "run", ".")
	write(map[string]string{"exercise3/main.go": `
package main

import (
	"fmt"

	"example.com/dining/kitchen"
)

func main() {
	var c kitchen.ticket
	fmt.Println(c.Table)
}
`})
	command("exercise3", "go", "build", ".")

	program("exercise4", `
package main

import "fmt"

var served int

func serve(dish string) {
	fmt.Println("serving", dish)
	served++
}

func main() {
	serve("soup")
	served = 10
	serve("stew")
	fmt.Println("served:", served)
}
`)

	// exercise 5: the path of each package, and who can import internal
	write(map[string]string{
		"cafe/go.mod":                         "module example.com/cafe\n\ngo 1.27\n",
		"cafe/grinder/grinder.go":         "package grinder\n\nfunc Grind() string { return \"ground\" }\n",
		"cafe/internal/prices/prices.go":    "package prices\n\nfunc Cortado() int { return 150 }\n",
		"cafe/bar/bar.go":                 "package bar\n\nimport \"example.com/cafe/internal/prices\"\n\nfunc Charge() int { return prices.Cortado() }\n",
		"cafe/main.go":                        "package main\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/cafe/bar\"\n\t\"example.com/cafe/grinder\"\n)\n\nfunc main() {\n\tfmt.Println(grinder.Grind(), bar.Charge())\n}\n",
	})
	command("cafe", "go", "list", "./...")
	command("cafe", "go", "run", ".")

	program("exercise8", `
package main

import (
	"fmt"
	"sync"
)

var menu = sync.OnceValue(func() []string {
	fmt.Println("loading the menu")
	return []string{"soup", "stew"}
})

func main() {
	fmt.Println("the kitchen opens")
	fmt.Println(len(menu()), len(menu()))
}
`)
}
