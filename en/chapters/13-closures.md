---
title: Closures and iterators
subtitle: Functions that remember
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

On the counter at the deli there's a **ticket dispenser**. You pull the paper and out comes number 1; the next customer pulls, and out comes 2. The dispenser knows nothing about ham or about customers. It only knows how to do one thing, give the next number, and to do that it **remembers** where it is.

If the fish counter puts in another dispenser just like it, that one starts at 1. Each one keeps its own count.

## The question

Can a function remember something between one call and the next, without using a variable that belongs to the whole program? And what does a function take along when you keep it to use it later?

## The idea

In Go, a function is **just another value**, like a number or a string: you can store it in a variable, pass it to another function and return it. And a function written inside another one can use the variables outside it. When it does, it **takes them along**: not a copy, but the variables themselves. That function, together with what it takes along, is called a **closure**.

| You write | What it means |
|---|---|
| `func double(x int) int` | a function with a name, the usual kind |
| `f := double` | `f` stores the function, not its result |
| `func(x int) int { return x / 2 }` | a function without a name, written where it's used |
| `func(yield func(int) bool)` | an **iterator**: a function that hands over values, one by one |

## Building it

### 1 · A function is a value

```go
package main

import "fmt"

func apply(prices []int, f func(int) int) []int {
	updated := make([]int, len(prices))
	for i, p := range prices {
		updated[i] = f(p)
	}
	return updated
}

func double(x int) int {
	return x * 2
}

func main() {
	menu := []int{8, 6, 12}
	fmt.Println(apply(menu, double))
	half := func(x int) int {
		return x / 2
	}
	fmt.Println(apply(menu, half))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-1.json","config":{"etiqueta":"func","idea":"Look at what f holds in each call to apply: it isn't a number, it's a function.","titulo":"The menu, doubled and halved"}}
```

`apply` doesn't know what it's going to do with each price: `f` tells it, and `f` is a function. The first time, `f` is `double`, and you get `[16 12 24]`. The second time, it's the function without a name that `main` stored in `half`, and you get `[4 3 6]`.

Look at the type: `func(int) int` means “a function that receives an `int` and returns an `int`”. Any function with that shape will do, whether it has a name or not. If it doesn't have one, Go gives it one, `main.main.func1`: the package, the function it's written in and a number. The viewer shortens it to `main.func1`, the first function without a name written inside `main`.

### 2 · The dispenser

:::{tip} Predict
`meat` and `fish` come from the same function. What does the last line print?
:::

```go
package main

import "fmt"

func dispenser() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	meat := dispenser()
	fish := dispenser()
	fmt.Println(meat(), meat(), meat())
	fmt.Println(fish())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-2.json","config":{"etiqueta":"closure","idea":"dispenser finishes right away, and its frame is erased. Where does n go on living?","titulo":"The next number"}}
```

`dispenser` creates `n`, returns a function that uses it, and finishes. Its frame is erased, but `n` isn't lost: since the function inside takes it along, Go has put it **on the heap** (chapter 9), not on the stack. Every time `meat` is called, it sees the same `n`, which goes 1, 2, 3. The card for `meat` shows it: the function, and the `n` it takes along, on the heap.

`fish` comes from another call to `dispenser`, which created another `n`. That's why it starts at 1: it prints `1 2 3` and then `1`. Each dispenser has its own count.

### 3 · The same variable, not a copy

A closure doesn't keep the value the variable had when the closure was created: it keeps **the variable**. If the variable changes later, the closure sees it.

```go
package main

import "fmt"

func main() {
	budget := 10
	fits := func(p int) bool {
		return p <= budget
	}
	fmt.Println(fits(8), fits(12))
	budget = 15
	fmt.Println(fits(12))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-3.json","config":{"etiqueta":"capture","idea":"Inside fits, budget isn't a copy: it's at the same address as in main.","titulo":"What fits in your pocket"}}
```

With 10 euros, an 8-euro dish fits and a 12-euro one doesn't: `true false`. Then `main` raises the budget to 15, and now `fits(12)` gives `true`, although nobody has touched `fits`. It's what happened in chapter 12 with the function in the `defer`, which changed the `err` of `charge`: it sees the variable outside, and it can read it and change it.

### 4 · Each pass, its own variable

In chapter 10, on each pass of `for _, p := range menu`, `p` was a copy of the card. But is it a single `p`, whose value changes on each pass, or a new `p` every time? Without closures it makes no difference. With closures, it does.

:::{tip} Predict
Three alerts are stored, one on each pass, and they're called at the end, when the loop is already over. Which table does each one say?
:::

```go
package main

import "fmt"

func main() {
	var alerts []func()
	for _, table := range []int{3, 5, 7} {
		alerts = append(alerts, func() {
			fmt.Println("table", table, "ready")
		})
	}
	for _, alert := range alerts {
		alert()
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-4.json","config":{"etiqueta":"Go 1.22","idea":"Look at what alerts holds after each pass: each alert carries its own table.","titulo":"Three alerts for the kitchen","notas":{"4":"`table = 5` appears: it's a new variable, the one for this pass. The `table` from before hasn't changed its value: the first alert still has its 3. It goes around once.","6":"`table = 7` appears, the one for the third pass. It goes around once."}}}
```

It prints `table 3 ready`, `table 5 ready` and `table 7 ready`. Each pass of the first `for` gets a brand-new `table`, and each alert takes its own along.

In the viewer, the card for `alert` shows it: each alert carries **a copy** of its `table`, stored inside it. Since nobody changes `table` after the alert is created, storing its value is enough for Go: it comes to the same thing as taking the variable along. That's also why the `table` of each pass can take up the same box on the stack as the one from the pass before: nobody needs the old one anymore.

It wasn't always like this. Until Go 1.22, released in February 2024, there was **a single** `table` for the whole loop, and its value changed on each pass. The three alerts took along the same variable, and by the time they were called it was 7: all three said `table 7 ready`. It was one of the most common mistakes in Go. A program whose `go.mod` says it's from before 1.22 still follows the old rule: that way, updating Go doesn't change what it means.

### 5 · Looping over a function

A `for … range` knows how to loop over a slice, a string or a map. Since Go 1.23 it can also loop over a **function**: one that, instead of returning a list, hands over the values one by one.

```go
package main

import (
	"fmt"
	"iter"
)

func countdown(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for i := range countdown(3) {
		fmt.Println(i)
	}
	fmt.Println("served!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-5.json","config":{"etiqueta":"iter.Seq","idea":"Look at the stack while each number is being printed: the body of the for is on top of the iterator.","titulo":"Three, two, one"}}
```

`countdown(3)` doesn't count anything: it returns a function, the **iterator**. The `for` calls it, and passes it another function, `yield`, which is **the body of the loop**: Go has turned it into a function, `main-range1`. Each time the iterator calls `yield(i)`, one pass runs with that `i`, and then it's back to the iterator, which picks up where it left off.

It prints `3`, `2`, `1` and `served!`. `iter.Seq[int]` is just a short name for the type `func(yield func(int) bool)`.

::::{div}
:class: afondo
### 6 · Stopping halfway

:::{tip} Predict
This dispenser never ends: the `for` inside it has no condition. Does the program go on giving out numbers forever?
:::

```go
package main

import (
	"fmt"
	"iter"
)

func dispense() iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := 1; ; n++ {
			fmt.Println("dispensing", n)
			if !yield(n) {
				fmt.Println("the dispenser stops")
				return
			}
		}
	}
}

func main() {
	for n := range dispense() {
		if n == 3 {
			break
		}
		fmt.Println("now serving", n)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-6.json","config":{"etiqueta":"break","idea":"The break is in main, but it's the iterator that notices: yield returns false to it.","titulo":"Up to the third one"}}
```

`yield` returns a `bool`: `true` if the loop wants more, `false` if it doesn't. With 1 and 2, the body serves them and returns `true`. With 3 it gets to the `break`, and `yield` returns `false`: the iterator prints `the dispenser stops` and finishes with `return`.

That's why every iterator has to look at what `yield` returns. If it went on calling it after a `false`, the program would panic.

### 7 · The keys of a map, in order

In chapter 8, to loop over a map in order, you used `slices.Sorted(maps.Keys(orders))` without quite knowing what it did. Now you can see it:

```go
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	menu := map[string]int{"tortilla": 8, "bravas": 6, "octopus": 14}
	for _, dish := range slices.Sorted(maps.Keys(menu)) {
		fmt.Println(dish, menu[dish])
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/13-closures-7.json","config":{"etiqueta":"maps.Keys","idea":"maps.Keys doesn't make a list: it hands over the keys one by one to slices.Sorted.","titulo":"The menu, in order","notas":{"2":"Before the first pass, `maps.Keys(menu)` hands over the keys to `slices.Sorted`, which gathers them in a slice and sorts it: `[bravas octopus tortilla]`. The `for` loops over that slice. `dish = \"bravas\"` appears. It goes around once."}}}
```

`maps.Keys(menu)` is an iterator, an `iter.Seq[string]`, that hands over the keys. `slices.Sorted` gathers them all in a slice, sorts it and returns it. It prints `bravas 6`, `octopus 14` and `tortilla 8`, always in that order.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| A function without a name | `func(x int) int { return x / 2 }` | `lambda x: x // 2`, with a single expression | `\|x\| x / 2` |
| What it takes along from outside | the variables themselves | the variables themselves | the variables, borrowed; with `move`, its own |
| Changing what is outside | just do it | only with `nonlocal` | the closure has to be `mut` |
| Keeping the variable of a `for` | one per pass (since 1.22) | one for the whole loop: they all see the last one | one per pass |
| An iterator of your own | a function that calls `yield` | a generator, with `yield` | a type with a `next` method |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, `[f() for f in [lambda: i for i in range(3)]]` gives `[2, 2, 2]`. In Rust, storing `Box::new(|| i)` without `move` in a `Vec` that outlives the loop doesn't compile: error `E0597`, `` `i` does not live long enough ``.
:::

## Connections

- **History.** The word *closure* comes from Peter Landin, who used it in 1964 in “The mechanical evaluation of expressions”: he was describing a machine for evaluating expressions, and that's what he called a function together with the variables it needs from outside. That's what a closure closes: the function is complete, with no loose ends.
- **History, again.** On February 29, 2020, Let's Encrypt, which gives out certificates so that websites can use `https`, found a bug in its program, written in Go: when it checked a request with several domains, it checked just one of them, several times. The bug affected about three million certificates, 2.6% of the ones in use, and Let's Encrypt announced that it would revoke them. In the [post](https://go.dev/blog/loopvar-preview) announcing the change in Go 1.22, David Chase and Russ Cox use it as an example: the program stored `&v`, the address of the variable of a `for`, which was the same on every pass.
- **Math.** A family of functions such as $f_a(x) = a \cdot x$ gives a different function for each $a$: $f_2$ doubles and $f_3$ triples. A function that returns a closure is just that: you give it $a$, and it returns $f_a$, with the $a$ stored inside.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/closures","texto":"Closures that ask for permission: borrowed, borrowed to change it, or their own, with move."},
{"libro":"python","ruta":"/chapters/functions-as-values","texto":"Functions you can pass, store and return, and lambda for the one-line ones."}
]}
```

## What is still missing

The `apply` from section 1 only works for slices of `int`. To double prices with decimals you'd need another one just like it, with `float64`; to turn a list of dishes into uppercase, another one with `string`. It's the same code three times, with only the type changed. Can you write it just once, for any type?

## Exercises

1. **Triple.** With the `apply` from section 1, write the function without a name that triples, and apply it to `[]int{1, 2, 3}`.

2. **Predict.** What does it print?

   ```text
   meat := dispenser()
   meat()
   other := meat
   fmt.Println(other(), meat())
   ```

3. **Predict.** What does it print?

   ```text
   total := 0
   sum := func(x int) { total += x }
   sum(5)
   sum(7)
   fmt.Println(total)
   ```

4. **A dispenser that starts where you say.** Change `dispenser` so that it receives the first number: `from(100)` gives `100`, `101`, `102`…

5. **Predict.** The three-part `for` also gets a brand-new variable on each pass. What does it print?

   ```text
   var fs []func() int
   for i := 0; i < 3; i++ {
       fs = append(fs, func() int { return i * i })
   }
   fmt.Println(fs[0](), fs[1](), fs[2]())
   ```

6. **Your own iterator.** Write `func evens(n int) iter.Seq[int]` so that it hands over the even numbers from 2 to `n`. With `for p := range evens(7)` it should print `2`, `4` and `6`.

::::{div}
:class: afondo
7. **The one that doesn't look.** This iterator doesn't look at what `yield` returns. What happens with this `for`?

   ```text
   func three() iter.Seq[int] {
       return func(yield func(int) bool) {
           yield(1)
           yield(2)
           yield(3)
       }
   }

   for n := range three() {
       if n == 2 {
           break
       }
   }
   ```

8. **Both at once.** `maps.All(menu)` is an `iter.Seq2[string, int]`: it hands over the key and the value at the same time. Write a `for` that loops over it and adds up the prices of the menu from section 7.
::::

## Answers

1. `fmt.Println(apply([]int{1, 2, 3}, func(x int) int { return x * 3 }))` prints `[3 6 9]`.
2. `2 3`. `other := meat` doesn't make another dispenser: it copies the function, and both of them carry the same `n`.
3. `12`. The function changes `total`, the variable outside, not a copy.
4. For example:

   ```text
   func from(first int) func() int {
       n := first - 1
       return func() int {
           n++
           return n
       }
   }
   ```

   You could also store `n := first` and return the value before adding one.

5. `0 1 4`. Each pass has its own `i`. Before Go 1.22 it printed `9 9 9`: the three functions saw the same `i`, which was 3 by the end.
6. For example:

   ```text
   func evens(n int) iter.Seq[int] {
       return func(yield func(int) bool) {
           for p := 2; p <= n; p += 2 {
               if !yield(p) {
                   return
               }
           }
       }
   }
   ```

::::{div}
:class: afondo
7. It panics. After the `break`, `yield(2)` returns `false`, but the iterator goes and calls `yield(3)`. Go doesn't allow that, and it stops the program with `panic: runtime error: range function continued iteration after function for loop body returned false`.
8. For example:

   ```text
   total := 0
   for _, price := range maps.All(menu) {
       total += price
   }
   fmt.Println(total)
   ```

   It prints `28`. The order doesn't matter here: a sum gives the same result in any order.
::::
