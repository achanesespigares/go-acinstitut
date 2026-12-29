---
title: The garbage collector
subtitle: Who empties the walk-in fridge
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In chapter 9 the kitchen had two places to keep things: each cook's **counter**, which is wiped clean when the recipe is finished (the stack), and the **walk-in fridge**, where whatever has to last longer is kept (the heap). The counter is no trouble. The fridge is: it keeps filling up with lunch boxes, and if nobody empties it, one day nothing else will fit.

But which boxes can you throw away? Only the ones nobody has any use for anymore. So, every now and then, someone takes stock: they look at what is on the counters and on the kitchen's bulletin board, follow each label that says “this is in the fridge, shelf 3”, and mark everything they find. Whatever hasn't been marked is something nobody can ask for: out it goes.

## The question

In Go nobody writes `free`, the way you do in C, and you don't have to say when you're done with something either. Who frees the memory in the fridge, and how does it know that it's no longer used?

## The idea

Go's **garbage collector** takes stock in exactly that way.

| | In the kitchen | In Go |
|---|---|---|
| the **roots** | what is on the counters and on the bulletin board | the variables on the stacks of all the goroutines, and the global ones |
| the **arrows** | the labels that say where each box is | pointers, slices, maps… |
| **alive** | a box you can get to by following labels from a counter | a value on the heap that you can get to from a root |
| **garbage** | a box that no label leads to anymore | a value on the heap that you can't get to |
| **mark and sweep** | mark what you can reach, and throw away the rest | *mark and sweep* |

What matters isn't whether someone points to a value, but whether you can **get to** it from the roots. Two boxes that point to each other, but that no label from outside leads to, are both garbage.

From this chapter on, the viewer shows the **walk-in fridge**: what is on the heap, who points to it, and what is garbage by now. So that you can see the collector go by, the programs call it by hand, with `runtime.GC()`. Normally there's no need: it goes by on its own.

## Building it

### 1 · What goes into the fridge

:::{tip} Predict
`onTheStack` returns a ticket; `inTheFridge` returns the address of a ticket. Which of the two ends up in the fridge?
:::

```go
package main

import "fmt"

type Ticket struct {
	Table int
	Dish  string
}

func onTheStack(table int) Ticket {
	return Ticket{table, "broth"}
}

func inTheFridge(table int) *Ticket {
	return &Ticket{table, "stew"}
}

func main() {
	a := onTheStack(4)
	b := inTheFridge(7)
	fmt.Println(a.Dish, b.Dish)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/22-recolector-1.json","config":{"etiqueta":"the heap","idea":"One ticket on the stack and another in the fridge.","titulo":"Counter or fridge?","camara":true}}
```

Only the stew ticket. `onTheStack` returns a copy of the ticket, which stays on `main`'s stack, in `a`: when `main` finishes, it will disappear along with its frame, without anybody having to do anything. `inTheFridge` returns `&Ticket{…}`, the address of a ticket that has to go on existing once `inTheFridge` has finished: the compiler sends it to the fridge (chapter 9's escape analysis). In the fridge, `b` points to it.

The collector only works on the fridge. That's why what doesn't escape gives it no work, and in a program that asks for little on the heap, you hardly notice the collector.

And the compiler is clever: if it puts `inTheFridge` inside `main` (that's called *inlining*), it sees that the ticket no longer leaves `main`, and keeps it on the stack. With `go build -gcflags=-m` it says so: `&Ticket{...} does not escape`. The viewer doesn't see that, because it compiles without putting functions inside others.

### 2 · When something is garbage

:::{tip} Predict
There's a ticket in the fridge, and `p` and `q` point to it. On which line does it become garbage?
:::

```go
package main

import "fmt"

type Ticket struct {
	Table int
	Dish  string
}

func newTicket(table int, dish string) *Ticket {
	return &Ticket{table, dish}
}

func main() {
	p := newTicket(4, "broth")
	q := p
	p = nil
	fmt.Println(q.Dish)
	q = nil
	fmt.Println("nobody points to the ticket for table 4")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/22-recolector-2.json","config":{"etiqueta":"garbage","idea":"Two arrows, and then none.","titulo":"Nothing leads there anymore","camara":true}}
```

With `p = nil` (step 6), the ticket is still alive: `q` points to it. It becomes garbage with `q = nil` (step 8), when you **can't get to it** from any variable anymore. But it doesn't disappear at that moment: it's still in the fridge until the collector goes by. And in this program it never does, because the program asks for so little that there's no need. When the program ends, all of its memory goes back to the system all at once.

In Go you don't say “I don't want this anymore”. It's enough to stop pointing to it.

### 3 · Seeing the collector go by

:::{tip} Predict
`runtime.AddCleanup(p, notify, p.Table)` registers a cleanup: when the collector collects the ticket, the runtime will call `notify(4)`. Who calls `notify`? When?
:::

```go
package main

import (
	"fmt"
	"runtime"
)

type Ticket struct {
	Table int
	Dish  string
}

var collected = make(chan int)

func notify(table int) {
	collected <- table
}

func main() {
	p := &Ticket{4, "broth"}
	runtime.AddCleanup(p, notify, p.Table)
	p = nil
	runtime.GC()
	table := <-collected
	fmt.Println("collected the ticket for table", table)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/22-recolector-3.json","config":{"etiqueta":"runtime.GC","idea":"The collector collects the ticket, and lets you know.","titulo":"Taking stock","camara":true}}
```

At step 5 the collector goes by: it marks what can be reached from the variables and throws away the rest, the ticket for table 4. And then in comes a goroutine that the program didn't start, `cleanups`: it belongs to the runtime itself, and it calls `notify(4)`. `notify` hands over the 4 through the channel, and `main` prints it. The ticket really has been collected.

`runtime.AddCleanup` arrived in Go 1.24. The cleanup doesn't receive the ticket (it no longer exists), but a value that you give it when you register it, here `p.Table`. If it received the ticket, or something that led to it, the ticket would still be alive because of the cleanup, and it would never be collected (exercise 4). And there's no guarantee that it gets called: if the program ends before the collector goes by, it isn't. It's for letting go of things outside Go (a file, memory from C), not for the logic of the program.

### 4 · Two that point to each other

:::{tip} Predict
Table 4 points to table 7, and 7 to 4. Then `a` and `b` become `nil`. Are they collected, even though they still point to each other?
:::

```go
package main

import (
	"fmt"
	"runtime"
)

type Table struct {
	Number int
	Beside *Table
}

var collected = make(chan int, 2)

func notify(number int) {
	collected <- number
}

func main() {
	a := &Table{Number: 4}
	b := &Table{Number: 7}
	a.Beside = b
	b.Beside = a
	runtime.AddCleanup(a, notify, a.Number)
	runtime.AddCleanup(b, notify, b.Number)
	a, b = nil, nil
	runtime.GC()
	first, second := <-collected, <-collected
	fmt.Println("collected tables", min(first, second), "and", max(first, second))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/22-recolector-4.json","config":{"etiqueta":"cycle","idea":"Two tables side by side, and nobody who can get to them.","titulo":"Tables pushed together","camara":true,"nombres":{},"notas":{"10":"It has already let you know about table 4. Now `cleanups` calls `notify` again, with `number = 7`: the other table."}}}
```

Both of them are collected (step 9). Each one has an arrow coming in from the other, but the collector doesn't count arrows: it starts from the roots, and from the variables you can't get to either of them anymore. A loose **cycle** is garbage like any other.

Not every language does it this way. If each value kept count of how many point to it and was freed when the count got to zero (**reference counting**), these two tables would always have a count of 1, and they would never be freed. It happens in Python without its cycle collector, and in Rust with `Rc` (in the box below).

::::{div}
:class: afondo
### 5 · A small slice that holds on to a big array

:::{tip} Predict
`small` looks at the first 3 of an array of 1000. Then `big` becomes `nil` and the collector goes by. Is the array collected?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"slices"
)

var collected = make(chan int, 1)

func notify(n int) {
	collected <- n
}

func main() {
	big := make([]int, 1000)
	runtime.AddCleanup(&big[0], notify, len(big))
	small := big[:3]
	big = nil
	runtime.GC()
	small = slices.Clone(small)
	runtime.GC()
	n := <-collected
	fmt.Println("collected an array of", n, "and what's left is", len(small))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/22-recolector-5.json","config":{"etiqueta":"slices","idea":"Three numbers holding on to a thousand.","titulo":"A little holds on to a lot","camara":true}}
```

Not at the first `runtime.GC()` (step 6): `small` looks at the same array (chapter 6) and, as long as you can get to it, no part of it can be thrown away. Three numbers hold on to a thousand. With `slices.Clone`, `small` now looks at a new array, of 3, and nobody points to the big one anymore (step 7); at the second `runtime.GC()` it's collected (step 8).

The same goes for text: a piece of a `string` looks at the same bytes (chapter 7). If you keep three letters from a 100 MB file, you keep the whole file. The solution is the same: make a copy of what you want to keep.

**When the collector goes by.** In a normal program you don't call `runtime.GC()`: the collector gets going on its own when the heap has grown enough since last time. How much is decided by `GOGC`, which is 100: if 10 MB are left alive after a pass, the next one starts at around 20 MB, what is alive plus as much again (plus a bit more for the roots). With `GOGC=50`, at around 15; with `GOGC=off`, it never goes by. And since Go 1.19, `GOMEMLIMIT` also puts a cap on all the memory: if the program gets close to the cap, the collector goes by sooner.

**While the program goes on.** Go's collector doesn't stop the program to take stock: it marks while the goroutines are working (it's *concurrent*), and it only stops them for an instant, at the beginning and at the end. So as not to miss anything the program moves in the meantime, it uses the **three colors**: white (not looked at), gray (reached, but with arrows still to follow) and black (reached and checked). Whatever ends up white is garbage. And each time the program writes a pointer during the marking, a small **write barrier** lets the collector know. It doesn't move anything either: what is in the fridge stays on its shelf.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Who frees | the collector, which walks the graph from the roots | each object counts how many point to it, and is freed when the count gets to zero | nobody at runtime: the compiler knows when the owner of each value is done |
| When | when the collector goes by | as soon as the last one stops pointing to it | on the way out of its owner's block |
| A loose cycle | it's collected | the `gc` module collects it, separately | with `Rc`, it's never freed: a leak |
| Letting you know when it's freed | `runtime.AddCleanup` | `weakref.finalize` | `Drop` |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** The first garbage collector was John McCarthy's, for Lisp: he describes it in “Recursive functions of symbolic expressions and their computation by machine, Part I” (*CACM*, April 1960). The idea of collecting the garbage **while** the program is working, with the three colors, comes from Edsger Dijkstra, Leslie Lamport and three other authors: “On-the-fly garbage collection: an exercise in cooperation” (*CACM* 21(11), 1978, [EWD 630](https://www.cs.utexas.edu/~EWD/transcriptions/EWD06xx/EWD630.html)). Go's own, a concurrent one, arrived in Go 1.5 (August 2015); Rick Hudson told the story in his talk at ISMM 2018, on the Go blog ([“Getting to Go”](https://go.dev/blog/ismmkeynote)). And since Go 1.26, Go uses a new collector, Green Tea, which according to the release notes spends between 10 and 40% less on collecting, in programs that use it a lot ([Go 1.26 release notes](https://go.dev/doc/go1.26)).
- **Math.** The heap is a **directed graph**: the values are the vertices, and the pointers are the edges. What is alive is the set of vertices that can be reached from the roots, and marking is a walk through the graph, as if it were a maze. Walking a graph takes time in proportion to what you reach: that's why marking costs as much as there is **alive**, not as much as there is garbage.
- **Back of the envelope.** With `GOGC = 100`, the heap gets up to twice what is alive before each pass: with 100 MB alive, up to around 200 MB. With `GOGC = 50`, up to around 150 MB, and the collector goes by twice as often. More memory, less work; less memory, more work.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/prestar","texto":"In Rust there's no collector: each value has an owner, and it's freed when the owner is done. The compiler checks it."}
]}
```

## What is still missing

So far, every program in this book has been a single file, with a `package main`. But `strings`, `sync` and `context` are packages written by others, and in chapter 20 you needed `go get` to bring in `errgroup`. How do you split a program into packages, why can some things be seen from outside and others not (what starts with a capital letter, promised in chapter 10), and what is a **module**?

## Exercises

1. **Garbage?** After these lines, what is in the fridge, and what is garbage?

   ```text
   a := &Ticket{1, "bread"}
   b := a
   a = &Ticket{2, "wine"}
   b = a
   ```

2. **Predict.** In section 2, `fmt.Println(p.Dish)` is added after `q = nil`. What happens?

3. **Do the math.** After a pass of the collector, 40 MB are left alive. At around how many MB does the next one start, with `GOGC=100`? And with `GOGC=50` and `GOGC=200`? (Leaving out the roots.)

4. **Predict.** In section 3, the cleanup receives the whole ticket: `runtime.AddCleanup(p, notify, p)`, with `func notify(c *Ticket)`. What happens?

5. **Another copy.** In section 5, instead of `slices.Clone(small)`, you write `append([]int(nil), small...)`. Is the big array collected? And with `small = small[:2]`?

6. **Write** `func firstFew(xs []int, n int) []int`, which returns the first `n` of `xs` without holding on to the array of `xs`. `firstFew([]int{4, 7, 9, 1}, 2)` should give `[4 7]`.

::::{div}
:class: afondo
7. **A weak pointer.** The `weak` package (Go 1.24) gives you pointers that **don't** hold on to anything: `w := weak.Make(p)`, and `w.Value()` returns `p`, or `nil` if it has already been collected. With `p := &Ticket{4, "broth"}`, what does `w.Value() != nil` give while `p` points to it? And after `p = nil` and `runtime.GC()`?

8. **Without a collector.** A program asks for 200 MB, 1 MB at a time, keeping only the last one, and prints whether the collector has gone by (`m.NumGC > 0`, with `runtime.ReadMemStats(&m)`). What does it print? And with `GOGC=off`?
::::

## Answers

1. There are two tickets in the fridge. The one for `wine` is alive: `a` and `b` point to it. The one for `bread` is garbage: with `a = &Ticket{2, "wine"}`, `b` still pointed to it, but after `b = a` nobody can get to it anymore.

2. A panic: `invalid memory address or nil pointer dereference`. `p` had been `nil` since step 6 (chapter 9). The collector has nothing to do with it: what you look at through a `nil` pointer doesn't exist.

3. At around 80 MB with `GOGC=100` (40 + 40); around 60 with `GOGC=50` (40 + 20); around 120 with `GOGC=200` (40 + 80).

4. A panic when the cleanup is registered: `runtime.AddCleanup: ptr is equal to arg, cleanup will never run`. If the cleanup receives the ticket, you can get to the ticket from the cleanup, and it could never be collected: Go detects it and won't let you do it.

5. With `append([]int(nil), small...)`, yes: it's another way of making a copy, in a new array. With `small = small[:2]`, no: it still looks at the same array, even if it sees less of it.

6. For example:

   ```text
   func firstFew(xs []int, n int) []int {
       return slices.Clone(xs[:n])
   }
   ```

7. `true` while `p` points to it, and `false` after that, because by then `w.Value()` gives `nil`. With `p = nil` you can't get to the ticket from any variable anymore (the weak pointer doesn't count), and the collector collects it. It's good for caches: keeping something as long as someone else is using it, without holding on to it.

8. `has the collector gone by? true`: the heap grows and the collector goes by several times. With `GOGC=off`, `false`: it never goes by, and the program is left with the 200 MB. That may be fine for a short program; in a server, the memory would run out.
