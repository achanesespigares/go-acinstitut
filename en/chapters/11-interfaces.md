---
title: Interfaces
subtitle: What it can do
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

At the end of the night, the **register** charges each table's bill: two dishes, a beer, a set menu. The register doesn't care what each thing is. It only asks each one the same question: “how much do you cost?”

Anything that can answer that question can be charged. A new dessert, which the register has never seen, is charged just the same, as long as it can say what its price is.

## The question

How do you write a function that works with cards of different types? What type do you give to what it receives?

## The idea

An **interface** is a type that doesn't say what something is like inside, but **what it can do**: a list of methods.

| You write | What it means |
|---|---|
| `type Billable interface { Price() int }` | anything that has a method `Price() int` is `Billable` |
| `var c Billable = Dish{…}` | `c` holds a `Dish`, and `Price` is all you can ask it for |
| `c.(Drink)` | is what is inside `c` a `Drink`? |
| `any` | the empty interface: anything goes |

In Go nobody signs up for an interface. You don't have to write “`Dish` is `Billable`”: if `Dish` has the method, it already is. The compiler checks it.

## Building it

### 1 · The bill

```go
package main

import "fmt"

type Billable interface {
	Price() int
}

type Dish struct {
	Name  string
	Euros int
}

func (p Dish) Price() int {
	return p.Euros
}

type Drink struct {
	Name  string
	Euros int
	Large bool
}

func (b Drink) Price() int {
	if b.Large {
		return b.Euros + 1
	}
	return b.Euros
}

func total(bill []Billable) int {
	sum := 0
	for _, c := range bill {
		sum += c.Price()
	}
	return sum
}

func main() {
	bill := []Billable{Dish{"tortilla", 8}, Drink{"beer", 2, true}}
	fmt.Println(total(bill))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-1.json","config":{"etiqueta":"interface","idea":"The same line, c.Price(), calls first one method and then another.","titulo":"The register"}}
```

`total` knows nothing about dishes or drinks: it receives a `[]Billable`. On the first pass, `c` holds a `Dish`, and `c.Price()` calls the `Price` of `Dish`. On the second it holds a `Drink`, and the same line calls the `Price` of `Drink`, which charges one euro more because it's large. It prints `11`.

Notice that the field is called `Euros` and the method is called `Price`. A `struct` can't have a field and a method with the same name.

### 2 · What an interface is like inside

:::{tip} Predict
`c` starts out with nothing in it. How many bytes does it take up, and what is in them?
:::

```go
package main

import "fmt"

type Billable interface {
	Price() int
}

type Dish struct {
	Name  string
	Euros int
}

func (p Dish) Price() int {
	return p.Euros
}

type Drink struct {
	Name  string
	Euros int
	Large bool
}

func (b Drink) Price() int {
	if b.Large {
		return b.Euros + 1
	}
	return b.Euros
}

func main() {
	var c Billable
	fmt.Println(c == nil)
	c = Dish{"tortilla", 8}
	fmt.Println(c.Price())
	c = Drink{"beer", 2, true}
	fmt.Println(c.Price())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-2.json","config":{"etiqueta":"16 bytes","idea":"Look at the two halves of c: what changes in each one when something else is assigned to it.","titulo":"What the register holds"}}
```

An interface value always takes up **16 bytes**, whatever it holds. The first 8 say **what type** the thing inside is, and where its methods are; the next 8 say **where** the value is. That's why an interface can hold a card of 24 bytes or one of 40: the card is kept somewhere else, and the interface only points to it.

At the beginning, both halves are zero: no type and no value. An interface like that is `nil`. When a `Dish` is assigned to it, Go stores a copy of the card somewhere else, and `c` holds the type and that address. `c.Price()` looks at the type, finds its method and calls it.

### 3 · What `fmt.Println` receives

`fmt.Println` prints numbers, strings, cards and maps. What it receives is of type `any`, the interface **without any methods**: everything satisfies it.

:::{tip} Predict
`Dish` has a method called `String`. What does the program print, `{tortilla 8}` or something else?
:::

```go
package main

import (
	"fmt"
	"strconv"
)

type Dish struct {
	Name  string
	Euros int
}

func (p Dish) String() string {
	return p.Name + ", " + strconv.Itoa(p.Euros) + " €"
}

func main() {
	tortilla := Dish{"tortilla", 8}
	fmt.Println(tortilla)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-3.json","config":{"etiqueta":"Stringer","idea":"Nobody calls String in main, but it gets called.","titulo":"The receipt"}}
```

`fmt.Println` checks whether what it gets has a method `String() string`. If it does, it calls it, and prints what it returns: `tortilla, 8 €`. That method makes up the interface `fmt.Stringer`, and `Dish` satisfies it without saying so.

This ties up the loose end from chapter 9. With `go build -gcflags=-m`, the compiler tells you several things about this program, and among them are these two lines:

```text
./program.go:19:13: ... argument does not escape
./program.go:19:14: tortilla escapes to heap
```

`Println` receives its arguments in a slice of `any`, which doesn't leave the function: “does not escape”. But, to put `tortilla` into an `any`, Go copies the card and the interface points to the copy. That copy goes to the heap: “escapes to heap”.

### 4 · A method that asks for the address

:::{tip} Predict
`SetMenu` has a method called `Price`. Does it compile?
:::

```go
package main

import "fmt"

type Billable interface {
	Price() int
}

type SetMenu struct {
	Euros int
}

func (m *SetMenu) Price() int {
	return m.Euros
}

func main() {
	var c Billable = SetMenu{12}
	fmt.Println(c.Price())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-4.json","config":{"etiqueta":"does not compile","idea":"The method belongs to *SetMenu, not to SetMenu.","titulo":"The menu without an address","traduce":{"cannot use SetMenu{…} (value of struct type SetMenu) as Billable value in variable declaration: SetMenu does not implement Billable (method Price has pointer receiver)":"a `SetMenu` isn't `Billable`: its method `Price` asks for the address of the menu, and here there is only a copy"}}}
```

`Price` has a `*SetMenu` receiver: it's a method of the **addresses** of menus. A plain `SetMenu` doesn't have it, so it isn't `Billable`. In chapter 10, `tortilla.Raise(2)` worked because Go took the address for you. Here it can't: the interface would hold a copy of the menu, and the method would change the copy, not the menu.

The fix is to store the address: `var c Billable = &SetMenu{12}`. It prints `12`.

### 5 · Asking what is inside

Sometimes you have to know what an interface holds. That's what the type `switch` is for.

```go
package main

import "fmt"

type Dish struct {
	Name  string
	Euros int
}

type Drink struct {
	Name  string
	Large bool
}

func describe(x any) string {
	switch v := x.(type) {
	case Dish:
		return "dish: " + v.Name
	case Drink:
		if v.Large {
			return "large drink: " + v.Name
		}
		return "drink: " + v.Name
	default:
		return "something else"
	}
}

func main() {
	things := []any{Dish{"tortilla", 8}, Drink{"beer", true}, 7}
	for _, x := range things {
		fmt.Println(describe(x))
	}
	b, ok := things[0].(Drink)
	fmt.Println(b, ok)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-5.json","config":{"etiqueta":"x.(type)","idea":"Inside each case, v has a different type.","titulo":"What is each thing?"}}
```

`switch v := x.(type)` looks at the type of what is inside `x` and goes into its `case`. Inside, `v` is no longer an `any`: in `case Dish` it's a `Dish`, and you can ask it for `v.Name`. The `7` is neither one thing nor the other, and it goes to `default`.

To ask about a single type there's `b, ok := things[0].(Drink)`. What is inside is a `Dish`, so `ok` is `false` and `b` is left with the zero value of `Drink`: it prints `{ false} false`. Without `ok`, with just `b := things[0].(Drink)`, the program would panic: `interface conversion: interface {} is main.Dish, not main.Drink`.

But if a program keeps asking what is inside, maybe the interface is missing a method. The good thing about `total` is that it doesn't have to ask anything.

### 6 · Numbered options: `iota`

:::{tip} Predict
A ticket can be ordered, in the kitchen or served. `String` is missing the case for `Served`. Does it compile? What does it print with the three of them?
:::

```go
package main

import "fmt"

type State int

const (
	Ordered State = iota
	InKitchen
	Served
)

func (e State) String() string {
	switch e {
	case Ordered:
		return "ordered"
	case InKitchen:
		return "in the kitchen"
	}
	return fmt.Sprintf("State(%d)", int(e))
}

func main() {
	for _, e := range []State{Ordered, InKitchen, Served} {
		fmt.Println(int(e), e)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-6.json","config":{"etiqueta":"iota","idea":"Three numbered options, and a switch that is missing one.","titulo":"How far along is the ticket?","notas":{"16":"It isn't `InKitchen`. And the `switch` has no more cases: it ends without going into any of them, and `String` goes on to the line after it. Nobody warns you that `Served` is missing."}}}
```

It compiles without a complaint, and prints `0 ordered`, `1 in the kitchen` and `2 State(2)`: the state `Served` has no `case`, so it slips through the `switch` and gets to the last line.

Many languages have a type for “one of these options and no other” (a sum type: the `enum` in Rust or Swift). Go doesn't. What it does is **number** the options. `type State int` is a new type, with an `int` inside. In a `const` block, `iota` is 0 on the first line, 1 on the second, 2 on the third…, and the lines that say nothing repeat the one above: `InKitchen` is `State = iota` with `iota` = 1. And with the method `String`, `fmt.Println` prints the name and not the number (section 3).

But a `State` is still a number. Nothing stops you from writing `State(7)`, which is none of the three. And nobody warns you if a `switch` is missing one: neither the compiler nor `go vet`. In Rust, a `match` that is missing a case doesn't compile (error `E0004`). In Go you have to ask a tool from outside the standard library, such as [`exhaustive`](https://github.com/nishanths/exhaustive) (v0.18.0, checked when this section was written):

```text
$ exhaustive ./...
main.go:14:2: missing cases in expression switch: Served
```

Two habits help. A `default` that makes some noise (that prints `State(7)`, as here, or that panics) makes visible what shouldn't happen. And the `String` method of a type with many options isn't written by hand: [`stringer`](https://pkg.go.dev/golang.org/x/tools/cmd/stringer) generates it, with `//go:generate stringer -type=State`.

::::{div}
:class: afondo
### 7 · An interface that isn't `nil`

:::{tip} Predict
`p` is `nil`, and `c` holds `p`. Is `c == nil`?
:::

```go
package main

import "fmt"

type Billable interface {
	Price() int
}

type Dish struct {
	Name  string
	Euros int
}

func (p *Dish) Price() int {
	return p.Euros
}

func find(name string) *Dish {
	return nil
}

func main() {
	p := find("octopus")
	var c Billable = p
	fmt.Println(p == nil, c == nil)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-7.json","config":{"etiqueta":"nil","idea":"Look at the first half of c: is it zero?","titulo":"The octopus that isn't there"}}
```

It prints `true false`. `c` holds a pointer that is `nil`, but it knows its type: `*Dish`. Its first half isn't zero, and an interface is only `nil` if both of its halves are. It's one of the best-known traps in Go, and it has its own entry in [the frequently asked questions](https://go.dev/doc/faq#nil_error). If `c.Price()` were called, the program would panic inside `Price`, when reading `p.Euros`.

The rule of thumb: if a function returns an interface and has nothing to return, it should return a plain `nil`, not a `nil` pointer.

### 8 · What the compiler no longer sees

```go
package main

import "fmt"

func main() {
	orders := map[any]int{}
	orders["tortilla"]++
	orders[[]string{"bread", "oil"}]++
	fmt.Println(orders)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/11-interfaces-8.json","config":{"etiqueta":"panic","idea":"In chapter 8, a slice as a key didn't compile. What about now?","titulo":"The order that doesn't fit in the notebook"}}
```

In chapter 8, `map[[]string]int` didn't compile: a slice can't be compared, so it can't be a key. With `map[any]int`, the key is an `any`, and an `any` can be compared. The compiler doesn't know what will be inside, and it lets it through. The program finds out when it runs, and it panics: `hash of unhashable type []string`.

That's the price of `any`: what the compiler used to check is now checked at runtime. That's why it's better to use interfaces with methods, which say something, and leave `any` for when anything really will do, as in `fmt.Println`.

**Checking that a type satisfies an interface.** Since a type never declares that it satisfies an interface, a change to one of its methods can make it stop satisfying it, and nobody notices until the type is used. To have the compiler watch over it from the start, you write a line that does nothing else: `var _ Billable = Dish{}`.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Saying what it can do | `type Billable interface {…}` | not needed (or `typing.Protocol`) | `trait Billable {…}` |
| Having a type satisfy it | having the method is enough | having the method is enough | you have to write `impl Billable for Dish` |
| If it doesn't satisfy it | it doesn't compile | it fails at runtime, when it's called | it doesn't compile |
| Different things in one list | `[]Billable` | any list | `Vec<Box<dyn Billable>>` |
| Asking what is inside | `c.(Drink)`, `switch x.(type)` | `isinstance(c, Drink)` | it's hardly ever done |
| One option out of several | constants with `iota`; nobody warns you if a case is missing | `enum.Enum` and `match`; nobody warns you at runtime | `enum` and `match`; if a case is missing, it doesn't compile (`E0004`) |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, a chair on the bill gives `'Chair' object has no attribute 'price'` only when it's time to charge for it; in Go and in Rust it never even gets to run.
:::

## Connections

- **History.** In 2015, Rob Pike summed up the Go way of programming in a few [proverbs](https://go-proverbs.github.io/). Two of them belong to this chapter: “the bigger the interface, the weaker the abstraction” and “`interface{}` says nothing”. Many interfaces in Go's library have a single method, such as `fmt.Stringer`, with `String`, or `io.Writer`, with `Write`.
- **On the inside.** Russ Cox, from the Go team, explained in 2009 [how those 16 bytes work](https://research.swtch.com/interfaces). The first half points to a table with the type and the methods that the interface asks for. Go doesn't work them all out when it compiles: it makes some of them the first time it needs them, and keeps them.
- **Math.** A set is a vector space if it has an addition and a multiplication by numbers that follow certain rules, without anyone declaring it. A Go interface works the same way: it's what it can do. But the compiler only checks that the methods are there, not that they follow the rules: a `Price` that returns a negative number will do too.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/traits","texto":"The license: in Rust you have to say that a type has it, with impl."},
{"libro":"python","ruta":"/chapters/classes-in-depth","texto":"Polymorphism with inheritance: different classes that answer to the same method."},
{"libro":"julia","ruta":"/chapters/multiple-dispatch","texto":"Which method is called depending on the type of all the arguments, not just the first one."}
]}
```

## What is still missing

In chapter 7, `strconv.Atoi` returned two things: a number and something of type `error`. What is an `error`? And how do you write a function that sometimes can't do its job, such as looking for a dish that isn't on the menu, without panicking and without returning a `nil` pointer that misleads whoever receives it?

## Exercises

1. **A dessert.** Write `type Dessert struct` with `Name` and `Euros`, and its method `Price`. Add a flan for 4 euros to the bill from section 1. What does `total` give?

2. **Predict.** With the bill from section 1, what does `fmt.Println(len(bill), bill[1].Price())` print?

3. **Does it compile?** What happens with this?

   ```text
   var c Billable = 5
   ```

4. **A nice receipt.** Give the `Drink` from section 1 a `String` method so that `fmt.Println(Drink{"beer", 2, true})` prints `beer (large)`, and `beer` if it isn't large.

5. **Is it a drink?** Write `func isDrink(c Billable) bool` with `_, ok := c.(Drink)`.

6. **Fix it.** The program from section 4 doesn't compile. Fix it by changing only the line in `main` that gives the error.

::::{div}
:class: afondo
7. **Predict.** What does it print? Fix it so that it prints `true`.

   ```text
   func find() Billable {
       var p *Dish
       return p
   }

   func main() {
       fmt.Println(find() == nil)
   }
   ```

   (With the `Dish` from section 7, which has `Price` on `*Dish`.)

8. **How much it takes up.** With the `Dish` from section 1, what does it print? Check it.

   ```text
   var c Billable = Dish{"tortilla", 8}
   fmt.Println(unsafe.Sizeof(c), unsafe.Sizeof(Dish{}))
   ```
::::

## Answers

1. `15`: 8 + 3 + 4.

   ```text
   type Dessert struct {
       Name  string
       Euros int
   }

   func (p Dessert) Price() int {
       return p.Euros
   }
   ```

   And in `main`: `bill := []Billable{Dish{"tortilla", 8}, Drink{"beer", 2, true}, Dessert{"flan", 4}}`.

2. `2 3`: the beer is large, and it costs 2 + 1.
3. It doesn't compile: `int does not implement Billable (missing method Price)`. An `int` has no `Price` method.
4. With the method below, `Println` prints `beer (large)`:

   ```text
   func (b Drink) String() string {
       if b.Large {
           return b.Name + " (large)"
       }
       return b.Name
   }
   ```

5. You keep only `ok`:

   ```text
   func isDrink(c Billable) bool {
       _, ok := c.(Drink)
       return ok
   }
   ```

6. `var c Billable = &SetMenu{12}`. It prints `12`.

::::{div}
:class: afondo
7. `false`: `find` returns an interface with type `*Dish` and value `nil`. With `return nil` it prints `true`.
8. `16 24`. The interface takes up 16 bytes: the type and the address. The card takes up 24: the string and the integer. The card doesn't fit in the interface: it's kept somewhere else.
::::
