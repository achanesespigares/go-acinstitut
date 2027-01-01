---
title: Channels
subtitle: Hand to hand
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

Between the kitchen and the dining room there's a little window: **the pass**. The cook puts down the broth, rings the bell, and a waiter picks it up.

In some restaurants, the pass has no shelf: the cook doesn't let go of the plate until a waiter has it in his hand. If nobody is there, the cook waits with the plate. If the waiter gets there first, he's the one who waits for something to come out. In others there's a shelf with room for two plates: the cook puts his down and goes back to the stove, and he only waits if the shelf is full.

## The question

In chapter 15, each goroutine did its work and printed it in the terminal. But `go f(x)` doesn't return anything. How does one goroutine pass a result to another? And how does the other one know that it's done?

## The idea

A **channel** is Go's version of the pass: a place where one goroutine **hands over** a value (*send*, in Go's messages) and another one **picks it up** (*receive*). Picking up waits for something to be there. And handing over, on a channel without a shelf, waits for someone to pick up: that way the value and the news that it's done arrive together.

| You write | What it means |
|---|---|
| `done := make(chan string)` | a pass for strings, without a shelf: from hand to hand |
| `done <- "broth"` | hands over `"broth"`; waits for someone to pick it up |
| `p := <-done` | picks up whatever comes; waits for someone to hand it over |
| `close(done)` | nothing else is going to come |
| `for p := range done` | picks up again and again, until it's closed and empty |
| `shelf := make(chan string, 2)` | with a shelf for 2: handing over only waits if it's full |

The arrow `<-` points to where the value is going: `done <- "broth"`, the broth goes into the channel; `<-done`, it comes out of it.

## Building it

### 1 · From hand to hand

:::{tip} Predict
`cook` takes 2 seconds and hands over the broth through the channel. What does `main` do in the meantime?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(dish string, done chan string) {
	time.Sleep(2 * time.Second)
	done <- dish
}

func main() {
	done := make(chan string)
	go cook("broth", done)
	fmt.Println("waiting for the broth…")
	p := <-done
	fmt.Println("ready:", p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-1.json","config":{"etiqueta":"chan","idea":"main gets to p := <-done before there's anything there. What does it do?","titulo":"The first pass"}}
```

`main` gets to `p := <-done` right away, and there it **stays, waiting**: there's nothing to pick up. After 2 seconds, `cook` hands over the broth, and `main` receives it and moves on.

A single line does two things: the broth gets to `main`, and `main` knows that `cook` has finished its work. There's no need for a `WaitGroup`.

`done` is of type `chan string`: only strings go through. What the variable holds is the address of the channel's card (in the viewer, 8 bytes), so `cook` receives a copy of the address and both goroutines use **the same** channel. As with maps, a channel is created with `make`.

### 2 · Whoever hands over waits too

:::{tip} Predict
Now the broth is ready after one second, but `main` doesn't come to pick it up until second 3. What does `cook` do in the meantime?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(done chan string) {
	time.Sleep(1 * time.Second)
	fmt.Println("kitchen: the broth is ready")
	done <- "broth"
}

func main() {
	done := make(chan string)
	go cook(done)
	time.Sleep(3 * time.Second)
	p := <-done
	fmt.Println("main: I pick up the", p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-2.json","config":{"etiqueta":"hand to hand","idea":"Look at cook's lane between second 1 and second 3.","titulo":"The cook with the plate in his hand"}}
```

`cook` gets to `done <- "broth"` at second 1, and can't let go of it: on a channel without a shelf, handing over **waits for someone to pick up**. It stays like that, plate in hand, until `main` gets to `<-done` at second 3. Then the broth goes from one to the other, and they both move on.

It doesn't matter who gets there first: the first one waits for the second. At that moment both goroutines are at the same point at the same time, and that's why an unbuffered channel is said to **synchronize** them: besides passing the value, it leaves both of them in a known state.

### 3 · Three cooks, three dishes

:::{tip} Predict
All three hand over through the same channel. The broth takes 3 seconds, the vegetables 1 and the bread 2. In what order do they come out?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(dish string, seconds int, done chan string) {
	time.Sleep(time.Duration(seconds) * time.Second)
	done <- dish
}

func main() {
	done := make(chan string)
	go cook("broth", 3, done)
	go cook("vegetables", 1, done)
	go cook("bread", 2, done)
	for range 3 {
		p := <-done
		fmt.Println("serving", p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-3.json","config":{"etiqueta":"several","idea":"They're started in one order. Do they come out in the same one?","titulo":"The complete ticket"}}
```

Out come vegetables, bread and broth: **in the order in which they finish**, not the one in which they were started. Many goroutines can hand over through one channel, and `main` picks up whatever arrives first.

This is the answer to what was still missing in chapter 15: the head chef receives each dish, the actual dish, to put it on a plate. And since she knows there are three of them, picking up three times also means waiting for them all to finish: it takes 3 seconds, as with the `WaitGroup`.

### 4 · Nobody on the other side

:::{tip} Predict
A single goroutine hands over and then picks up. What happens?
:::

```go
package main

import "fmt"

func main() {
	done := make(chan string)
	done <- "broth"
	fmt.Println(<-done)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-4.json","config":{"etiqueta":"deadlock","idea":"main hands over on line 7. Who is going to pick it up?","titulo":"A pass without a waiter"}}
```

`main` hands over on line 7 and waits for someone to pick up. But the one who was going to pick up is `main`, on the next line, which it never gets to. There's no goroutine left that can do anything, and Go detects it:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan send]:
main.main()
	/tmp/look-and-see-go/program.go:7 +0x36
exit status 2
```

`[chan send]` says where `main` got stuck: handing over through a channel. There are two ways to fix it: have **another goroutine** pick up, or give the channel a **shelf**, as in section 6.

### 5 · No more to come: `close`

:::{tip} Predict
`kitchen` hands over two dishes and closes the channel. `main` loops over the channel with `for … range` and then picks up once more. What does the last line print?
:::

```go
package main

import "fmt"

func kitchen(dishes chan string) {
	for _, p := range []string{"broth", "bread"} {
		dishes <- p
	}
	close(dishes)
}

func main() {
	dishes := make(chan string)
	go kitchen(dishes)
	for p := range dishes {
		fmt.Println("serving", p)
	}
	p, ok := <-dishes
	fmt.Printf("%q %v\n", p, ok)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-5.json","config":{"etiqueta":"close","idea":"How does the for in main know that no more dishes are going to come?","titulo":"The kitchen closes"}}
```

`for p := range dishes` picks up dish after dish. But `main` doesn't know how many are going to come: left at that, it would wait for a third one that never arrives. That's why `kitchen` **closes** the channel when it finishes: `close(dishes)` is how it says “no more to come”. The `for` ends when the channel is closed and has nothing left.

Picking up from a channel that is closed and empty doesn't wait: it gives the zero value of the type, `""`, and the second variable, `ok`, says `false`, “nobody handed this over”. It prints `"" false`. It's the same two-answer question as with maps, `v, ok := m[k]` (chapter 8).

The one who hands over does the closing, and only if the one who picks up needs to know that it's over. Not closing a channel isn't an error: the collector cleans it up when nobody uses it anymore (chapter 22).

### 6 · The shelf: a buffered channel

:::{tip} Predict
Now the channel has room for 2. A single goroutine, `main`, hands over two dishes in a row. Does it get stuck, as in section 4?
:::

```go
package main

import "fmt"

func main() {
	shelf := make(chan string, 2)
	shelf <- "broth"
	shelf <- "bread"
	fmt.Println("on the shelf:", len(shelf), "of", cap(shelf))
	fmt.Println("serving", <-shelf)
	shelf <- "wine"
	fmt.Println("serving", <-shelf)
	fmt.Println("serving", <-shelf)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-6.json","config":{"etiqueta":"buffer","idea":"Look at the shelf: what goes in, and which end it comes out of.","titulo":"Room for two"}}
```

`make(chan string, 2)` makes a channel with a **buffer**, a shelf with 2 slots. Handing over leaves the dish on the shelf and moves on, without waiting for anybody, as long as there's room. That's why nothing gets stuck here, even though there's only one goroutine.

What goes in first is what comes out first: broth, bread and wine, in that order. It's a **queue**. `len(shelf)` says how many dishes there are right now, and `cap(shelf)`, how many it can hold, as with slices (chapter 6).

When the shelf is full, handing over waits again: you'll see it in section 7. And a shelf doesn't change what happens at the end: if nobody ever picks it up, the dish stays there.

::::{div}
:class: afondo
### 7 · The full shelf

:::{tip} Predict
`kitchen` wants to put three dishes on a shelf for 2. `main` doesn't start picking up until second 1, and after that it takes a second to deliver each dish. Where does `kitchen` get stuck waiting?
:::

```go
package main

import (
	"fmt"
	"time"
)

func kitchen(shelf chan string) {
	for _, p := range []string{"broth", "bread", "wine"} {
		shelf <- p
	}
	close(shelf)
}

func main() {
	shelf := make(chan string, 2)
	go kitchen(shelf)
	time.Sleep(time.Second)
	for p := range shelf {
		fmt.Println("serving", p)
		time.Sleep(time.Second)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-7.json","config":{"etiqueta":"full","idea":"The broth and the bread fit. What about the wine?","titulo":"No room for the wine"}}
```

The broth and the bread fit on the shelf. The wine doesn't: `kitchen` waits **for a slot to open up**, from the beginning until second 1, when `main` takes the broth off. The wine goes into that slot, and `kitchen` can move on: it closes the channel and finishes.

Notice what happens next: the channel is already closed, but it still has the bread and the wine. `for … range` picks them up all the same, at seconds 2 and 3, and it only ends when the channel is closed **and empty**. Closing says “no more to come”, not “throw away what is there”.

A shelf doesn't make a program any more correct: it just lets whoever hands over get a little ahead. If the one in this program had room for 3, `kitchen` wouldn't wait at all; if it had room for 0, it would wait for every dish.

### 8 · Handing over only: the direction of a channel

```go
package main

import "fmt"

func kitchen(dishes chan<- string) {
	dishes <- "broth"
	fmt.Println(<-dishes)
}

func main() {
	dishes := make(chan string, 1)
	kitchen(dishes)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/16-canales-8.json","config":{"etiqueta":"chan<-","idea":"kitchen should only hand over. Who makes sure of that?","titulo":"A one-way window","traduce":{"invalid operation: cannot receive from send-only channel chan<- string dishes (variable of type chan<- string)":"`dishes` is a channel for handing over only (`chan<- string`): you can't pick up from it"}}}
```

`chan<- string` is a channel for **handing over only**, and `<-chan string`, one for picking up only. `main` passes `kitchen` its ordinary `chan string`, and Go converts it on its own: inside `kitchen`, that channel is only good for handing over. Picking up from it doesn't compile.

That way, the first line of a function says what the function does with the channel, and the compiler makes sure of it. It's the usual thing in a big program: `func kitchen(dishes chan<- string)` hands over, `func diningRoom(dishes <-chan string)` picks up.

There are two things you can't do, and you find out at runtime, with a panic: **handing over through a closed channel** (`panic: send on closed channel`) and **closing it twice** (`panic: close of closed channel`). And a channel without `make`, which is `nil`, makes both the one who hands over and the one who picks up wait forever.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Creating it | `make(chan string)` | `queue.Queue()` | `mpsc::channel()` |
| Handing over | `c <- v` | `q.put(v)` | `tx.send(v)` |
| Picking up | `<-c` | `q.get()` | `rx.recv()` |
| Does handing over wait? | without a buffer, for someone to pick up; with a buffer, if it's full | only if it has a maximum size and is full; by default, never | `channel()`, never; `sync_channel(n)`, if it's full; `sync_channel(0)`, for someone to pick up |
| “No more to come” | `close(c)` | `q.shutdown()` (since 3.13) | when the last `tx` disappears |
| Picking up until the end | `for v := range c` | a loop until the exception `queue.ShutDown` | `for v in rx` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. All three pass values from one thread to another without either of them touching the other's variables. The difference is in the waiting: in Go, the unbuffered channel is the usual one; in Python and in Rust, the usual thing is that handing over never waits, and the queue grows as much as it needs to.
:::

## Connections

- **History.** In August 1978, Tony Hoare published in *Communications of the ACM* [“Communicating Sequential Processes”](https://www.cis.upenn.edu/~lee/07cis505/Lec/78Hoa.pdf): programs made of processes that share nothing and communicate by handing each other values, where the one handing over and the one picking up wait for each other. [Go's frequently asked questions](https://go.dev/doc/faq#csp) say that its concurrency comes from that family of ideas, with a contribution of its own: channels as values that you can store and pass to a function.
- **A motto.** The guide [*Effective Go*](https://go.dev/doc/effective_go#sharing) sums it up like this: *“Do not communicate by sharing memory; instead, share memory by communicating”*. Whoever receives the broth through the channel is the only one who touches it from then on. Sharing variables between goroutines is possible too, with care: that's chapter 18.
- **Math.** A shelf is a **queue**, and there's a simple law for queues, **Little's law** (John Little, [1961](https://doi.org/10.1287/opre.9.3.383)): on average, what is in the queue equals what arrives per unit of time multiplied by how long each thing takes to leave, $L = \lambda W$. If 2 dishes come out per minute and each one spends a minute and a half on the shelf, on average there are $2 \cdot 1.5 = 3$ dishes: a shelf for 2 would often be full, and the kitchen would have to wait.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"mpsc channels between threads: the value you send now belongs to whoever receives it, and the compiler checks it."}
]}
```

## What is still missing

`main` picks up from one channel and waits. But a head chef watches the kitchen window, the door where the customers come in and the clock, all at once: she sees to **whatever happens first**. With `<-done`, `main` can only wait for one thing. How do you wait for several channels at once, or for one of them with a time limit?

## Exercises

1. **The result of a calculation.** Write `func double(n int, r chan int)`, which hands over `2*n` through `r`, and a `main` that starts it with `go`, with 21, and prints what it receives.

2. **Predict.** What does it print?

   ```text
   c := make(chan int, 3)
   c <- 1
   c <- 2
   fmt.Println(len(c), cap(c))
   fmt.Println(<-c, <-c)
   ```

3. **Without closing.** In section 5, take out `close(dishes)`. What happens? Why?

4. **Fixing the deadlock.** Fix the program from section 4 in both ways: with a buffer, and with another goroutine that hands over.

5. **Adding up what comes in.** Three goroutines hand over the prices 8, 6 and 12 through a `chan int`. `main` picks up three times and prints the total.

6. **Predict.** What happens?

   ```text
   c := make(chan string, 1)
   close(c)
   c <- "broth"
   ```

::::{div}
:class: afondo
7. **A `nil` channel.** What does this program do? How is it like section 4?

   ```text
   var c chan string
   go func() { c <- "broth" }()
   fmt.Println(<-c)
   ```

8. **A chain of goroutines.** Write `func peel(in <-chan string, out chan<- string)`, which picks up each vegetable, hands over `"peeled: " + v` and, when it finishes, closes `out`. In `main`, one goroutine hands over `"potato"` and `"carrot"` through a channel and closes it, another one runs `peel`, and `main` prints what comes out.
::::

## Answers

1. For example:

   ```text
   func double(n int, r chan int) {
       r <- 2 * n
   }

   func main() {
       r := make(chan int)
       go double(21, r)
       fmt.Println(<-r)
   }
   ```

   It prints `42`.

2. `2 3` and then `1 2`: two inside, room for three, and they come out in the order in which they went in.

3. The broth and the bread come out, and then the program stops with `fatal error: all goroutines are asleep - deadlock!`. `kitchen` finishes without closing, and the `for` in `main` is left waiting for a third dish: nobody else is going to hand anything over, and Go detects it. The stack trace says `goroutine 1 [chan receive]`.

4. With a buffer: `done := make(chan string, 1)`; the broth stays on the shelf and `main` picks it up on the next line. With another goroutine: `go func() { done <- "broth" }()` instead of `done <- "broth"`. Both of them print `broth`.

5. For example:

   ```text
   c := make(chan int)
   for _, p := range []int{8, 6, 12} {
       go func() { c <- p }()
   }
   total := 0
   for range 3 {
       total += <-c
   }
   fmt.Println(total)
   ```

   It prints `26`. The order in which they arrive isn't promised, but the sum is the same.

6. `panic: send on closed channel`. Even if there's room on the shelf, a closed channel no longer takes anything.

7. `c` is `nil`: `make` was never called. Handing over and picking up through a `nil` channel wait forever, so both goroutines are left waiting and Go detects the deadlock: `fatal error: all goroutines are asleep - deadlock!`. The stack trace says so: `goroutine 1 [chan receive (nil chan)]`. It's section 4 all over again, but without any real channel.

8. For example:

   ```text
   func peel(in <-chan string, out chan<- string) {
       for v := range in {
           out <- "peeled: " + v
       }
       close(out)
   }

   func main() {
       vegetables := make(chan string)
       peeled := make(chan string)
       go func() {
           vegetables <- "potato"
           vegetables <- "carrot"
           close(vegetables)
       }()
       go peel(vegetables, peeled)
       for v := range peeled {
           fmt.Println(v)
       }
   }
   ```

   It prints `peeled: potato` and `peeled: carrot`. Each channel is closed by whoever hands over through it: the first one, by the goroutine without a name; the second one, by `peel`. When `vegetables` is closed, the `for` in `peel` ends; `peel` then closes `peeled`, and that ends the `for` in `main`. It's an assembly line: chapter 20 calls it a **pipeline**.
