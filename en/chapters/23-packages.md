---
title: Packages and modules
subtitle: To each station its own counter
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

As long as the restaurant was small, a single cook did everything. Now there are **stations**: the cold station, the pastry station, the grill. Each one has its own space, its containers and its quirks, and it only shows the others what it leaves at **the pass**: “cheesecake, ready”. How it makes it, in what order and with what tricks is its own business. That way the pastry station can change its recipe without the grill noticing.

Before the first ticket, each station does its **mise en place**: it chops, measures and gets ready whatever it's going to need. And it does so in order: if the pastry station needs the cream that the cold station whips, the cold station goes first.

What isn't made in-house comes from outside. The restaurant has a **list of suppliers**: the olive oil, from such and such a mill, and from this year's harvest at the earliest. And it keeps the **packing slips**, with a seal that says exactly what arrived, so that it notices right away if one day they bring something else.

## The question

So far, every program in this book has been a single file. How do you split a program into pieces that don't get in each other's way? What does each piece see of the others, what gets done before `main`, and how does Go know which version to use of each piece that comes from outside?

## The idea

| | In the kitchen | In Go |
|---|---|---|
| **package** | a station, with its own space | a folder with `.go` files that start with the same `package` |
| **exported** | what the station leaves at the pass | what starts with a **capital letter**: `Prepare`, `Dish` |
| **unexported** | what stays in the station | what starts with a lowercase letter: `served`, `doneness` |
| **initialization** | the mise en place, before the first ticket | the package's variables and its `init`s, before `main` |
| **module** | the restaurant, with its list of suppliers | a folder with a `go.mod` file |
| **`go.sum`** | the packing slips, with their seal | the fingerprint of what was downloaded from each module |

A **package variable** is one that is declared outside every function. It doesn't live in any frame on the stack: it lasts for the whole program, and any function in the package can see it. From this chapter on, the viewer shows it in a box of its own, **package `main`**, and it also shows what Go does with it before it calls `main`.

Several files and several packages, on the other hand, are something the viewer can't draw: it follows a single file. That part is shown with real modules, put together and compiled with `go` (almost everything you see here is in `checks/23-packages-a`).

## Building it

### 1 · Before `main`

:::{tip} Predict
`dishes` is worked out from what is on the menu, and `init` adds a flan to the menu. What does `main` print: 2 or 3?
:::

```go
package main

import "fmt"

var menu = []string{"soup", "stew"}
var dishes = count(menu)

func count(c []string) int {
	return len(c)
}

func init() {
	menu = append(menu, "flan")
	fmt.Println("init: the menu has", len(menu), "dishes")
}

func main() {
	fmt.Println("main: dishes is", dishes)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/23-paquetes-1.json","config":{"etiqueta":"init","idea":"What Go does before it calls main.","titulo":"The mise en place"}}
```

It prints `main: dishes is 2`. Before it calls `main`, Go **initializes the package**, and it does so in two stages:

1. First, the **package variables**. The ones whose value is known at compile time, such as `menu`, already have it when the program starts. The ones whose value isn't, such as `dishes`, which calls `count`, are worked out now, in a function that Go writes for you, `main.init` (step 1). When `dishes` is worked out, the menu has two dishes.
2. Then, the **`init`** functions that you've written (step 3). This one adds the flan, but `dishes` had already been worked out: it isn't worked out again.

`init` receives nothing and returns nothing, and it can't be called: `init()` from `main` doesn't compile (`undefined: init`, in `checks/23-packages-c`). Go calls it, once, and only Go. It's for getting ready what doesn't fit in a single expression. If it does fit, a variable with its value is better: you can read it at a glance, without looking for where it changes.

### 2 · Who needs whom

:::{tip} Predict
The four variables are in a `var` block, in the order `a`, `b`, `c`, `d`. `f` adds one to `d` and returns it. In what order are they worked out, and what does `main` print?
:::

```go
package main

import "fmt"

var (
	a = c + b
	b = f()
	c = f()
	d = 3
)

func f() int {
	d++
	return d
}

func main() {
	fmt.Println(a, b, c, d)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/23-paquetes-2.json","config":{"etiqueta":"order","idea":"The order is decided by who depends on whom.","titulo":"First whatever is needed"}}
```

It prints `9 4 5 5`. They aren't worked out in the order of the lines, but in this one: `d`, `b`, `c` and `a`.

`d = 3` is known at compile time: it's already 3 when the program starts. `a` is the first in the block, but it needs `c` and `b`, which don't have a value yet, so it waits. `b` calls `f`, which uses `d`, which is already there: so `b` goes, and `d` becomes 4 (steps 2 to 4). Then `c`, and `d` becomes 5. And at last `a`, which now has what it needs: 5 + 4 = 9 (steps 7 and 8).

Go's rule: at each step it works out the first variable, in the order in which they're written, that **doesn't depend on any that hasn't been worked out**. To know what a variable depends on, Go also looks inside the functions it calls (`b` depends on `d` through `f`). This example, with its four letters, is the one in the Go specification.

And if a variable ends up depending on itself, no order is possible: `var total = count()` with `count` returning `total + 1` doesn't compile (`initialization cycle for total`, in `checks/23-packages-c`).

### 3 · The package remembers; functions come and go

:::{tip} Predict
`serve` adds one to `served` each time it serves a dish. Two are served. What does `main` print at the end?
:::

```go
package main

import "fmt"

var served int

func serve(dish string) {
	fmt.Println("serving", dish)
	served++
}

func main() {
	serve("soup")
	served := 10
	serve("stew")
	fmt.Println("served:", served)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/23-paquetes-3.json","config":{"etiqueta":"package variables","idea":"A variable outside every function, and another one that hides it.","titulo":"Two served"}}
```

It prints `served: 10`, not 2. Look at the package's box: `served` goes up to 1 and then to 2, while the frames of `serve` appear and are erased. A package variable isn't in any frame: it lasts for the whole program, and whoever names it can change it.

But at step 6 **another** `served` appears, in the frame of `main`: `served := 10` declares a new variable, which hides the package's own (the “hidden” of chapter 2). From then on, inside `main`, `served` is `main`'s. `serve`, which is outside, still sees the package's and raises it to 2, but `main` prints its own: 10.

With `served = 10`, without the colon, there would be no new variable: you'd be changing the package's `served` (exercise 4).

A package variable is convenient, but it has a price: any function in the package can change it, so when it has a strange value, you have to look in all of them. And if several goroutines touch it, it needs a lock (chapter 18). That's why they aren't used much, and when they are, it's almost always for things that don't change.

### 4 · Splitting the program into packages

:::{tip} Predict
The kitchen moves to a package of its own, `kitchen`, with a `Dish` that has `Name` and `doneness`. From `main`, can you read `p.Name`? And `p.doneness`?
:::

A **package** is a folder. All of its files start with the same `package` line, and they're compiled together: what is in one file can be seen from another one in the same folder, without doing anything. The restaurant ends up like this:

```text
restaurant/
├── go.mod
├── main.go
└── kitchen/
    └── kitchen.go
```

`go.mod` comes from `go mod init`, which gives the module its name:

```text
$ go mod init example.com/restaurant
go: creating new go.mod: module example.com/restaurant
```

```text
module example.com/restaurant

go 1.27.5
```

The package `kitchen`, in `kitchen/kitchen.go`:

```go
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
```

And `main.go`, which uses it:

```go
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
```

```text
$ go run .
risotto 2
```

**The path of a package** is the module's path plus its folder: `example.com/restaurant/kitchen`. That's what goes in the `import`. And from outside, whatever belongs to the package is named with the package's name in front: `kitchen.Prepare`, like `strings.ToUpper`. `go list ./...` lists the module's packages:

```text
$ go list ./...
example.com/restaurant
example.com/restaurant/kitchen
```

**What starts with a capital letter can be seen from outside** (chapter 10's promise). `Dish`, `Name`, `Prepare` and `Served` are exported; `doneness` and `served` aren't. If `main` tries to touch them, it doesn't compile:

```text
$ go build .
# example.com/restaurant
./main.go:11:16: p.doneness undefined (cannot refer to unexported field doneness)
./main.go:12:22: name served not exported by package kitchen
```

The rule in the specification is that and nothing more: a name is exported if it starts with an uppercase letter (from any alphabet) and it's declared outside every function, or it's the name of a field or of a method. There's no `public` or `private`: the first letter says it, and you see it everywhere the name is used.

That's why `kitchen` offers `Served()` and not the variable: from outside you can **read** how many have been served, but only `kitchen` can change it. The day the kitchen changes how it counts them, `main` won't notice. It's the station that only shows the pass.

**Several files, one package.** If `kitchen.go` grows, it's split into `kitchen.go` and `salt.go`, in the same folder and with the same `package kitchen`. For Go they're still a single package: what starts with a lowercase letter in one of them can be seen in the other.

### 5 · The module: `go.mod`, `go get` and `go.sum`

:::{tip} Predict
Your module asks for version v1.2.0 of a module A. Another module that you use asks for v1.4.0 of A, and the latest version is v1.9.0. Which one does Go use?
:::

A **module** is a set of packages that are published and versioned together: a folder with a `go.mod`. The `errgroup` from chapter 20 is in the module `golang.org/x/sync`. To use it, you ask for it with `go get`:

```text
$ go mod init kitchen
go: creating new go.mod: module kitchen
$ go get golang.org/x/sync
go: added golang.org/x/sync v0.25.0
```

`go.mod` writes down the **minimum version** that is needed:

```text
module kitchen

go 1.27.5

require golang.org/x/sync v0.25.0
```

And `go.sum`, the **fingerprint** of what was downloaded:

```text
golang.org/x/sync v0.25.0 h1:dJnifr0nMV8/SBnBvdo4eSGGnrc3O4FFx6IqvtLcmRs=
golang.org/x/sync v0.25.0/go.mod h1:sUUOizhqBxiL6pEWpqNLUiaJn1ShEbZ6BBqskPbjZm0=
```

(Done when this chapter was written, with a network connection. Today you may get a newer version.)

**Versions** have three numbers, `v1.4.2`: the last one goes up with fixes, the middle one with new things that don't break anything, and the first one when something no longer works as before. Go takes this seriously: within the same major version, the new has to work wherever the old one did. If a module breaks something and moves to v2, it changes its name: `example.com/kitchen/v2`. For Go it's another module, and a program can use both at once.

**Which version is used.** Each `go.mod` says the **minimum** it needs of each module. Go gathers everybody's minimums and, for each module, picks the highest of those minimums: the lowest version that satisfies them all. In the “Predict”, v1.4.0. Not v1.9.0: nobody has asked for the latest one, and nobody has tried it with your program. It's called **minimal version selection**, and the beauty of it is that the result doesn't change just because someone publishes something new tomorrow: the same list gives the same build. To move to the latest one, you ask for it: `go get golang.org/x/sync@latest`.

**`go.sum`.** Each line has a module, its version and a fingerprint (`h1:` is SHA-256): one for the module's files and another for its `go.mod`. If one day what is downloaded doesn't give the same fingerprint, `go` refuses to use it. And the first time, it also checks the fingerprint against a public database, `sum.golang.org`. Both files, `go.mod` and `go.sum`, are kept with the code.

**`go mod tidy`.** Right after the `go get`, `go.mod` has `// indirect` after `golang.org/x/sync`, because `go get` doesn't look at the code. `go mod tidy` does: it adds what is imported and missing, takes out what isn't needed, and leaves the line clean. It's the command you'll use almost always.

**The `go` line.** `go 1.27.5` says which version of Go the module is written with, and since Go 1.21 it's a real minimum: an older Go refuses to compile it.

```text
$ GOTOOLCHAIN=local go build .
go: go.mod requires go >= 1.99 (running go 1.27.5; GOTOOLCHAIN=local)
```

(Without `GOTOOLCHAIN=local`, `go` would try to download that Go.) The `go` line also decides which rules of the language apply. It's what you saw in chapter 13: a module with `go 1.21` still follows the old rule for the `for`, the one where all the passes share the variable, and from `go 1.22` on, each pass has its own. That way, a new Go doesn't change what old code does.

Since Go 1.16, everything is compiled as a module, whether there's a `go.mod` or not.

::::{div}
:class: afondo
### 6 · Several `init`s, and in what order

:::{tip} Predict
Two `init` functions in the same file. Are both of them called? In what order? How many tables does `main` open with?
:::

```go
package main

import "fmt"

var tables = 4

func init() {
	fmt.Println("init 1: setting up", tables, "tables")
}

func init() {
	tables = tables * 2
	fmt.Println("init 2: now there are", tables)
}

func main() {
	fmt.Println("main: opening with", tables, "tables")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/23-paquetes-4.json","config":{"etiqueta":"several init","idea":"Two init functions, one after the other.","titulo":"Two mise en place"}}
```

Both are called, in the order in which they're written (step 3), and `main` opens with 8 tables. A package can have as many `init`s as it likes, even several in the same file: it's the only function name that can be repeated. (Internally, Go calls them `init.0`, `init.1`…)

**With several files**, the order is the one in which `go` gives the files to the compiler: alphabetical. `zeta.go` and `alpha.go`, each with its own `init`:

```text
$ go run .
init from alpha.go
init from zeta.go
main
```

**With several packages**, each one is initialized just once, and before the package that imports it: when `main.init` starts, `fmt` is already good to go. If two packages don't depend on each other, the one whose path comes first in alphabetical order goes first (the specification has set it that way since Go 1.21). It all happens in a single goroutine, one package after another.

It's better not to depend on any of this. An `init` that needs another one to have done something first is a trap: renaming a file is enough to change the order.

**`sync.OnceValue`.** If getting something ready is expensive (reading a file, connecting to something), there's no need to do it in an `init`, before knowing whether it's going to be used. `sync.OnceValue` (Go 1.21) gets it ready the first time it's asked for, and returns the same thing from then on, even if several goroutines ask for it at once:

```go
var menu = sync.OnceValue(func() []string {
	fmt.Println("loading the menu")
	return []string{"soup", "stew"}
})

func main() {
	fmt.Println("the kitchen opens")
	fmt.Println(len(menu()), len(menu()))
}
```

```text
the kitchen opens
loading the menu
2 2
```

It's loaded once, and when it's needed, not before (exercise 8).
::::

::::{div}
:class: afondo
### 7 · What only the house can see: `internal`, and cycles

:::{tip} Predict
`restaurant` has a folder `internal/recipe`. `kitchen`, from the same module, imports it. Can someone else's module import it too?
:::

No. A folder called `internal` can only be imported by the code that is **inside the folder that contains it**: here, all of `restaurant`. `kitchen` uses it without any trouble, and from another module, `go` refuses:

```text
$ go build -mod=mod .
package example.com/other
	main.go:6:2: use of internal package example.com/restaurant/internal/recipe not allowed
```

It's the capital letter, but one floor up: what starts with a capital letter in `recipe` can be seen in all of `restaurant`, but nowhere else. That way a module can be split into many packages without all of them becoming part of what it promises the world. The standard library uses it a lot: of the 384 packages that `go list std` lists in Go 1.27.5, 186 have `internal` in their path. (The rule has existed since Go 1.4, only for the standard library, and for everything since Go 1.5.)

**Cycles.** If `kitchen` imports `dining` and `dining` imports `kitchen`, it doesn't compile:

```text
$ go build .
package cycle
	imports cycle/dining from main.go
	imports cycle/kitchen from dining.go
	imports cycle/dining from kitchen.go: import cycle not allowed
```

Without cycles, there's always an order for initializing: first the ones that import nothing, and then on up. When a cycle turns up, it's usually because the two packages are really one, or because what they share has to go into a third one that both of them import.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| The unit | the package: a folder | the module: a file; the package, a folder | the *crate*, and inside it its modules (`mod`) |
| What can be seen from outside | what starts with a capital letter | everything: `_served` is private only by convention, and `kitchen._served` works | what is marked with `pub`; `p.doneness` without `pub` gives `E0616` |
| Before `main` | package variables and `init`s, in order | the module's code, the first time it's imported (a second `import` doesn't repeat it) | nothing: a `static` can only call `const` functions (`E0015`) |
| Getting ready on first use | `sync.OnceValue` | `functools.cache` | `LazyLock` |
| Versions | `go.mod` and `go.sum` | `pyproject.toml`, and a separate file with pinned versions | `Cargo.toml` and `Cargo.lock` |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** Until 2018, the `go` command knew nothing about versions: code from outside lived under `GOPATH`, and `go get` brought in the latest there was. In February 2018 Russ Cox presented `vgo`, a prototype, in a series of articles on his blog, with **minimal version selection**. Modules came in, as an experiment, in Go 1.11 (August 24, 2018), and became the normal way in Go 1.16, in February 2021 ([“New module changes in Go 1.16”](https://go.dev/blog/go116-module-changes)).
- **Math.** The `import`s form a **directed graph without cycles**: the packages are the vertices, and each `import` is an arrow. A graph like that always has a **topological order**, a line in which each vertex comes after all the ones it points to, and that's the order of initialization. With a cycle there isn't one: that's why Go doesn't allow them. And minimal version selection is a **maximum of minimums**: for each module, the highest of the minimums that the others ask for.
- **Back of the envelope.** You ask for `v1.2.0` of a module; two others that you use ask for `v1.4.0` and `v1.3.1`. Go picks the maximum of {1.2.0, 1.4.0, 1.3.1}: `v1.4.0`. Tomorrow `v1.9.0` comes out: Go still picks `v1.4.0`, because the minimums haven't changed. To move up, someone has to ask for it.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/modulos","texto":"In Rust, what can be seen from outside is marked with pub, and Cargo places the orders."},
{"libro":"python","ruta":"/chapters/modules","texto":"In Python a module is a file, and its code runs the first time it's imported."},
{"libro":"haskell","ruta":"/capitulos/modulos","texto":"In Haskell the module's header lists what it exports, and Cabal brings in what comes from outside."}
]}
```

## What is still missing

Splitting the program into packages gives you something else: a package that only shows a few functions can be **tested** from outside, the way someone else would use it. But so far, to know whether something worked, you had to run it and look at what it printed. How do you write a test that checks it on its own, every time something changes? With a `_test.go` file in the same package, and `go test` (chapter 24).

## Exercises

1. **Predict.** In what order are `total`, `price` and `servings` worked out? What does it print?

   ```text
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
   ```

2. **Predict.** What does it print, if the second `init` is written **after** `main`?

   ```text
   var dishes = []string{"soup"}

   func init() { dishes = append(dishes, "stew") }

   func main() { fmt.Println(dishes) }

   func init() { dishes = append(dishes, "flan") }
   ```

3. **A lowercase type.** In the package `kitchen`, `type ticket struct{ Table int; notes string }` and `func New(table int) ticket`. From `main`, do `c := kitchen.New(4)` and `fmt.Println(c.Table)` work? And `var c kitchen.ticket`?

4. **Predict.** In section 3, `served := 10` is changed to `served = 10`. What does it print?

5. **Paths.** A module `example.com/cafe` has the folders `grinder`, `bar` and `internal/prices`. What is the path of each package? Can `bar` import `prices`? And a module `example.com/other`?

6. **Which version.** Your module asks for v1.2.0 of A and v1.0.0 of B. B asks for v1.5.0 of A. A exists up to v1.8.0. Which one does Go use? Then you write v1.3.0 by hand on A's line in `go.mod` and run `go mod tidy`: does anything change?

::::{div}
:class: afondo
7. **A cycle.** Does this compile? Why?

   ```text
   var total = count()

   func count() int {
       return total + 1
   }
   ```

8. **On first use.** Rewrite section 1 so that the menu is prepared with `sync.OnceValue` the first time it's asked for, and not in an `init`. With `fmt.Println("the kitchen opens")` at the beginning of `main`, which comes out first, “the kitchen opens” or “loading the menu”?
::::

## Answers

1. First `price` (it's already 3 at the start, because it's known at compile time), then `servings` (it calls `count`, which sees `price = 3`) and finally `total`, which needs the other two. It prints:

   ```text
   count: price is already 3
   12 3 4
   ```

2. `[soup stew flan]`. The `init`s are called in the order in which they're written, and all of them before `main`, wherever they are.

3. The first part, yes: it prints `4`. `New` is exported, and so is the field `Table`, even though the type isn't. The second part, no: `name ticket not exported by package kitchen`. From outside you can use a `ticket` that you're given, but you can't name the type. It compiles, but it's odd: if you export `New`, you normally export the type too (`Ticket`).

4. `served: 11`. There's no new variable anymore: `served = 10` changes the package's own, which was 1; the second dish raises it to 11, and `main` prints the package's.

5. `example.com/cafe/grinder`, `example.com/cafe/bar` and `example.com/cafe/internal/prices`. `bar` can import `prices`: it's inside `cafe`, the folder that contains `internal`. `example.com/other` can't: `use of internal package … not allowed`.

6. v1.5.0: the highest of the minimums (1.2.0 and 1.5.0). Nobody asks for v1.8.0. Writing v1.3.0 by hand changes nothing: B still asks for v1.5.0, and `go mod tidy` puts v1.5.0 back on the line. (`go get A@v1.3.0` does manage it, but at a price: it takes B down to a version that is happy with v1.3.0 or, if there isn't one, it takes B out of `go.mod`.)

7. It doesn't compile: `initialization cycle for total`. To work out `total` you have to call `count`, and `count` uses `total`: it depends on itself. Go doesn't look at which branch it's used in: if the function names it, that's enough.

8. For example:

   ```text
   var menu = sync.OnceValue(func() []string {
       fmt.Println("loading the menu")
       return []string{"soup", "stew"}
   })

   func main() {
       fmt.Println("the kitchen opens")
       fmt.Println(len(menu()), len(menu()))
   }
   ```

   “the kitchen opens” comes out first: the menu is prepared at the first `menu()`, and the second one doesn't load it again. It prints `2 2`.
