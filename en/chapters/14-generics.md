---
title: Generics
subtitle: One recipe, many types
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In the kitchen's walk-in fridge there are **lunch boxes with a blank label**: “Contains: ______”. The same box will do for the broth, for the croquetas or for the sauce. Nobody makes a different box for each thing.

But as soon as you write “broth” on the label, that box is for broth. Nobody puts croquetas in it, and whoever opens it knows what they're going to find.

## The question

The `apply` from chapter 13 only works for `[]int`. Do you have to write it again for `[]float64`, and once more for `[]string`, changing only the type? Or can you write it just once, with the type left blank?

## The idea

Besides its arguments, a function can have **type parameters**: types left blank, in square brackets, that are filled in when you use it. And each type parameter says which types it accepts: its **constraint**.

| You write | What it means |
|---|---|
| `func apply[T any](xs []T, f func(T) T) []T` | `T` is a type left blank; `any` means that any type will do |
| `apply(prices, double)` | Go infers that `T` is `int` from what it receives |
| `func largest[T cmp.Ordered](xs []T) T` | `T` has to be a type that can be ordered with `<` and `>` |
| `type Stack[T any] struct { … }` | a type with a type left blank: `Stack[string]`, `Stack[int]`… |

## Building it

### 1 · The same function, for any type

```go
package main

import (
	"fmt"
	"strings"
)

func apply[T any](xs []T, f func(T) T) []T {
	updated := make([]T, len(xs))
	for i, x := range xs {
		updated[i] = f(x)
	}
	return updated
}

func double(x int) int {
	return x * 2
}

func main() {
	fmt.Println(apply([]int{8, 6, 12}, double))
	fmt.Println(apply([]string{"bread", "wine"}, strings.ToUpper))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-1.json","config":{"etiqueta":"[T any]","idea":"Look at the name of the frame in each call: it isn't the same apply.","titulo":"One recipe for everything"}}
```

It's the `apply` from chapter 13 with `T` instead of `int`. The first call gives it a `[]int`, and Go infers that `T` is `int`: you get `[16 12 24]`. The second gives it a `[]string`, and `T` is `string`: you get `[BREAD WINE]`.

Look at the frame. It doesn't say `apply`, but `apply[go.shape.int]` and, later, `apply[go.shape.string]`. At compile time, Go has made **a copy of `apply` for each shape of data** it's given: one for integers and another for strings. Inside, everything has its real type: `xs` is a `[]int` or a `[]string`.

### 2 · What you can't do with just any type

:::{tip} Predict
This function looks for the most expensive one. Does it compile?
:::

```go
package main

import "fmt"

func largest[T any](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	fmt.Println(largest([]int{8, 6, 12}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-2.json","config":{"etiqueta":"any","idea":"The error isn't in main: it's inside largest, even though it's only used with int.","titulo":"Which is the most expensive?","traduce":{"invalid operation: x > m (type parameter T cannot use operator >)":"you can't do `x > m`: `T` is a type left blank, and not every type can be compared with `>`"}}}
```

It doesn't compile. `any` promises that `T` can be **any** type, and there are types that can't be compared with `>`: a `struct`, a slice, a function. Go checks `largest` just once, without looking at what it's used with, and it can't know that here `T` will be `int`.

It's like the label on the lunch box: if it says “anything”, you can't take it for granted that what's inside can be ordered.

### 3 · Asking for what you need

For `largest` to compile, `T` has to promise something more than `any`: that it can be ordered. That promise is already written in the `cmp` package.

```go
package main

import (
	"cmp"
	"fmt"
)

func largest[T cmp.Ordered](xs []T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	fmt.Println(largest([]int{8, 6, 12}))
	fmt.Println(largest([]string{"octopus", "bravas", "tortilla"}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-3.json","config":{"etiqueta":"cmp.Ordered","idea":"With strings, > compares in alphabetical order: tortilla comes after octopus.","titulo":"The most expensive and the last one on the menu"}}
```

`cmp.Ordered` is the **constraint**: it lets through integers, floats and strings, which are the types that can be compared with `<` and `>`. With it, `x > m` compiles. It prints `12` and, with the strings, `tortilla`, the last one in alphabetical order.

And if somebody tries `largest([]Dish{…})`, now the error comes up in the call, which is where the mistake is: `Dish does not satisfy cmp.Ordered`.

### 4 · A custom constraint

A constraint is an interface, like the ones in chapter 11. But, besides methods, it can say **which types** will do, separated by `|`:

```go
package main

import "fmt"

type Euros int

type Number interface {
	~int | ~float64
}

func sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(sum([]float64{2.5, 1.25}))
	fmt.Println(sum([]Euros{8, 6, 12}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-4.json","config":{"etiqueta":"~int","idea":"total always starts at the zero value of its type: 0 for float64 and 0 for Euros.","titulo":"The bill, in whatever you like"}}
```

`Number` accepts `int` and `float64`. The tilde, `~int`, means “`int` **or any type made from `int`**”, such as `Euros`. Without the tilde, `sum([]Euros{…})` wouldn't compile: `Euros` isn't `int`, even though underneath that's what it is.

`var total T` is a variable of the type left blank, and it starts, like every variable, at its zero value (chapter 2). It prints `3.75` and `26`.

### 5 · A type with a type left blank

It isn't just functions. A type can have type parameters too, and its methods use them:

```go
package main

import "fmt"

type Stack[T any] struct {
	items []T
}

func (p *Stack[T]) Push(x T) {
	p.items = append(p.items, x)
}

func (p *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(p.items) == 0 {
		return zero, false
	}
	x := p.items[len(p.items)-1]
	p.items = p.items[:len(p.items)-1]
	return x, true
}

func main() {
	var plates Stack[string]
	plates.Push("deep")
	plates.Push("flat")
	fmt.Println(plates.Pop())
	fmt.Println(plates.Pop())
	fmt.Println(plates.Pop())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-5.json","config":{"etiqueta":"Stack[T]","idea":"The last plate you put on is the first one you take off.","titulo":"The stack of plates"}}
```

It's the stack of plates from chapter 5: last on, first off. `Stack[string]` is a stack of strings; `Stack[int]` would be another one, of numbers, with the same code.

`Pop` returns two things, like a map with `v, ok`: the plate, and whether there was one. With the stack empty, it returns `zero`, the zero value of `T` (here `""`), and `false`. It prints `flat true`, `deep true` and, at the end, ` false`: an empty string and `false`.

::::{div}
:class: afondo
### 6 · One copy per shape

:::{tip} Predict
`first` is called with four different types. How many copies of `first` has Go made?
:::

```go
package main

import "fmt"

type Euros int

func first[T any](xs []T) T {
	return xs[0]
}

func main() {
	a, b := "bread", 8
	fmt.Println(first([]int{8, 6}))
	fmt.Println(first([]Euros{3, 4}))
	fmt.Println(*first([]*string{&a}))
	fmt.Println(*first([]*int{&b}))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-6.json","config":{"etiqueta":"go.shape","idea":"Look at the name of the frame in each call: two of them come up twice.","titulo":"Molds"}}
```

Two. `int` and `Euros` share `first[go.shape.int]`: internally they're the same, eight bytes with an integer. And all pointers, whatever they point to, share `first[go.shape.*uint8]`: a pointer takes up eight bytes with an address, whether it points to a string or to a number.

That's how Go has compiled generics since version 1.18. For each **shape** of data it makes one copy of the function. Two types have the same shape if they're made from the same basic type, such as `int` and `Euros`, or if both of them are pointers. Whatever changes between types of the same shape, such as which method to call, it looks up at runtime in a **dictionary** that it passes behind the scenes. Rust makes one copy for each type, and Python makes none.

### 7 · When Go can't guess

Go infers `T` from what the function receives. But what if it doesn't receive anything?

```go
package main

import "fmt"

func empty[T any]() []T {
	return nil
}

func main() {
	orders := empty()
	fmt.Println(len(orders))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/14-genericos-7.json","config":{"etiqueta":"cannot infer","idea":"empty doesn't receive anything Go could infer T from.","titulo":"The lunch box without a label","traduce":{"in call to empty, cannot infer T (declared at ./program.go:5:12)":"in the call to `empty`, there's no way to infer what `T` is (the type left blank on line 5)"}}}
```

It doesn't compile: nothing in `empty()` says what type `T` is. You have to write it, in square brackets: `orders := empty[string]()`. That's like filling in the label by hand.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| A generic function | `func first[T any](xs []T) T` | `def first[T](xs: list[T]) -> T` | `fn first<T: Copy>(xs: &[T]) -> T` |
| Asking for what you need | an interface: `cmp.Ordered` | not needed: you find out at runtime | a *trait*: `T: PartialOrd` |
| If the type won't do | it doesn't compile | it fails at runtime, if it gets to that line | it doesn't compile |
| How many copies it compiles | one per shape of data | none: there's no compile step | one per type |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, the types in square brackets are only for the reader and for tools such as `mypy`: `first(5)` does get to run, and it fails with `TypeError: 'int' object is not subscriptable`. In Rust, `a > b` with a `T` without constraints gives the error `E0369`, like section 2.
:::

## Connections

- **History.** Generics arrived with Go 1.18, on [March 15, 2022](https://go.dev/blog/go1.18), more than twelve years after Go was made public. The Go team announced them as the biggest change in the history of the language, and they had been what Go users asked for most.
- **History, again.** Before that, so as not to get it wrong, Rob Pike wrote to Philip Wadler, one of the authors of Haskell and of Java's generics, to ask whether he'd like to help them get polymorphism right. Out of that came [Featherweight Go](https://arxiv.org/abs/2005.11710) (2020), a small mathematical model of Go with generics, in which they proved that the design held up before programming it.
- **Math.** “For every set $A$, the identity function $\mathrm{id}_A(x) = x$”. That sentence defines many functions at once, one for each $A$: that's what `func id[T any](x T) T` does. And since `id` knows nothing about `T`, the only thing it can do is return $x$: the type alone already says what the function does.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/traits","texto":"Generics with traits, and a copy of the code for each type: monomorphization."},
{"libro":"haskell","ruta":"/capitulos/clases","texto":"Type classes: Go's constraints, thirty years earlier."},
{"libro":"c","ruta":"/chapters/qsort","texto":"Without generics: qsort sorts anything with void* and a size, and nobody checks the type."}
]}
```

## What is still missing

So far, the program does a single thing at a time: when `main` calls `apply`, it waits for it to finish. But in a real kitchen, while the broth is boiling, someone chops the vegetables and someone else does the dishes. Can a program do several things at once?

## Exercises

1. **Counting.** Write `func count[T comparable](xs []T, x T) int`, which says how many times `x` is in `xs`. Try it with `[]string{"bread", "wine", "bread"}` and `"bread"`.

2. **Predict.** Does it compile? What does it print?

   ```text
   fmt.Println(largest([]float64{2.5, 9, 1}))
   ```

3. **Fix it.** This doesn't compile. Why? Fix it in two ways.

   ```text
   fmt.Println(sum([]int64{1, 2}))
   ```

4. **Two types left blank.** Write `func transform[T, U any](xs []T, f func(T) U) []U` and use it to turn `[]int{8, 6}` into `[]string{"8 €", "6 €"}`.

5. **Predict.** What does it print?

   ```text
   var tables Stack[int]
   tables.Push(4)
   n, ok := tables.Pop()
   m, ok2 := tables.Pop()
   fmt.Println(n, ok, m, ok2)
   ```

6. **Your own generic type.** Write `type Pair[A, B any] struct { First A; Second B }` and create a `Pair[string, int]` with `"tortilla"` and `8`.

::::{div}
:class: afondo
7. **How many copies?** With the `first` from section 6, how many copies does Go make if it's called with `[]float64`, `[]int`, `[]bool` and `[]*Euros`?

8. **With a method.** This constraint asks for a method, like the interfaces in chapter 11. Write `total[T Billable](xs []T) int` so that it adds up the `Price()` of each one, and try it with two `Dish` values.

   ```text
   type Billable interface {
       Price() int
   }
   ```
::::

## Answers

1. It prints `2`.

   ```text
   func count[T comparable](xs []T, x T) int {
       n := 0
       for _, y := range xs {
           if y == x {
               n++
           }
       }
       return n
   }
   ```

   `comparable` is the constraint for the types that can be compared with `==`: without it, `y == x` doesn't compile.

2. It compiles: `float64` is in `cmp.Ordered`. It prints `9`.
3. `int64` isn't in `Number`, which only lets through `~int` and `~float64`: `int64 does not satisfy Number`. You can fix it by converting the data to `int`, or by adding `~int64` to `Number`: `~int | ~int64 | ~float64`.
4. For example:

   ```text
   func transform[T, U any](xs []T, f func(T) U) []U {
       updated := make([]U, len(xs))
       for i, x := range xs {
           updated[i] = f(x)
       }
       return updated
   }

   fmt.Println(transform([]int{8, 6}, func(p int) string { return strconv.Itoa(p) + " €" }))
   ```

   It prints `[8 € 6 €]`. Go infers `T` from the slice and `U` from what the function returns.

5. `4 true 0 false`. The second time the stack is empty: `Pop` returns the zero value of `int` and `false`.
6. `p := Pair[string, int]{"tortilla", 8}`, and `fmt.Println(p)` prints `{tortilla 8}`.

::::{div}
:class: afondo
7. Four: one for `float64`, one for `int`, one for `bool` and the one for pointers.
8. For example, with the `Dish` from chapter 11:

   ```text
   type Dish struct {
       Name  string
       Euros int
   }

   func (p Dish) Price() int { return p.Euros }

   func total[T Billable](xs []T) int {
       t := 0
       for _, x := range xs {
           t += x.Price()
       }
       return t
   }

   fmt.Println(total([]Dish{{"tortilla", 8}, {"bravas", 6}}))
   ```

   It prints `14`. With the `total` from chapter 11, which received `[]Billable`, each dish went inside an interface. Not here: `xs` really is a `[]Dish`.
::::
