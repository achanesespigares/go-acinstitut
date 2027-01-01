---
title: select
subtitle: Waiting for several
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

The head chef has two windows in front of her: the one for the hot kitchen and the one for the cold kitchen. Each one has its own bell. She doesn't stand there looking at just one of them: she sees to **whichever rings first**. And she carries a kitchen timer: if the broth for table 4 isn't out in three minutes, she serves them some bread in the meantime.

Sometimes she just takes a look: she checks whether there's anything on the shelf and, if there's nothing, she moves on to something else, without waiting.

## The question

In chapter 16, `p := <-done` waited for **one** channel. How do you wait for several at once and see to the first one that is ready? And how do you put a time limit on that wait?

## The idea

`select` is a `switch` for channels. Each `case` hands over or picks up through a channel. The `select` waits until one of them can be done, and goes into that one.

| You write | What it means |
|---|---|
| `select { case p := <-hot: … case p := <-cold: … }` | waits for both at once; goes into the first one that is ready |
| `case <-time.After(3 * time.Second):` | a timer: it's a channel that gives the signal once 3 seconds have gone by |
| `default:` | if nothing is ready, it doesn't wait: it goes here |
| several ready at once | it picks one at random |
| `select {}` | without cases: it waits forever |

## Building it

### 1 · Two windows

:::{tip} Predict
The broth comes out after 2 seconds through the hot window, and the salad after one second through the cold one. In what order does `main` print them?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(dish string, seconds int, window chan string) {
	time.Sleep(time.Duration(seconds) * time.Second)
	window <- dish
}

func main() {
	hot := make(chan string)
	cold := make(chan string)
	go cook("broth", 2, hot)
	go cook("salad", 1, cold)
	for range 2 {
		select {
		case p := <-hot:
			fmt.Println("from the hot kitchen:", p)
		case p := <-cold:
			fmt.Println("from the cold kitchen:", p)
		}
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-1.json","config":{"etiqueta":"select","idea":"main waits for two channels at once. Which one does it see to first?","titulo":"Two bells"}}
```

It prints `from the cold kitchen: salad` first and then `from the hot kitchen: broth`. Look at what the `select` does on each pass: first it **prepares its cases**, one by one (the viewer stops at each `case`), and then, since none of them is ready, `main` waits for both at once. At second 1 the salad comes in through `cold`, and `main` goes into that case.

In chapter 16, three cooks handed over through **the same** channel, and `main` didn't know who each dish came from. Here each one has its own channel, and the case it goes into says where the dish came from.

### 2 · With a timer

:::{tip} Predict
The broth takes 5 seconds. The `select` has another case: `time.After(3 * time.Second)`. What does it print?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(dish string, seconds int, window chan string) {
	time.Sleep(time.Duration(seconds) * time.Second)
	window <- dish
}

func main() {
	hot := make(chan string)
	go cook("broth", 5, hot)
	select {
	case p := <-hot:
		fmt.Println("serving", p)
	case <-time.After(3 * time.Second):
		fmt.Println("the broth is taking too long: I'll serve bread")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-2.json","config":{"etiqueta":"time.After","idea":"The broth and the timer are racing. Which one gets there first?","titulo":"If it isn't out in three minutes"}}
```

`time.After(3 * time.Second)` returns a channel that delivers the current time once 3 seconds have gone by. It's one more case of the `select`: after 3 seconds it's ready, before the broth is, and `main` prints `the broth is taking too long: I'll serve bread`.

Look at what happens to `cook`: when it finally has the broth, after 5 seconds, it will try to hand it over, and there won't be anybody on the other side. Here it doesn't matter, because `main` finishes, and the program with it. In a program that goes on running, that goroutine would be left waiting forever, taking up memory: it's a **leak**. The fix is simple (exercise 3), and chapter 19 comes back to it.

### 3 · Looking without waiting: `default`

:::{tip} Predict
`look` has a `select` with one case and a `default`. It's called twice: with the shelf empty and with the broth on it. What does it print each time?
:::

```go
package main

import "fmt"

func look(shelf chan string) {
	select {
	case p := <-shelf:
		fmt.Println("there is", p)
	default:
		fmt.Println("nothing yet")
	}
}

func main() {
	shelf := make(chan string, 1)
	look(shelf)
	shelf <- "broth"
	look(shelf)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-3.json","config":{"etiqueta":"default","idea":"The first time there's nothing there. Does it wait?","titulo":"A look at the shelf"}}
```

The first time, `shelf` is empty: the case isn't ready and, since there's a `default`, the `select` **doesn't wait**: it goes to `default` and prints `nothing yet`. The second time, the broth is already on the shelf, and it goes into the case: `there is broth`.

With `default`, a `select` never waits. It's good for checking whether there's something there and getting back to work if there isn't, and also for trying to hand something over without getting stuck (exercise 4).

### 4 · A loop and a closing signal

:::{tip} Predict
`kitchen` hands over two dishes and then closes the channel `closing`. `main` repeats a `select` with both channels. When does it finish?
:::

```go
package main

import (
	"fmt"
	"time"
)

func kitchen(dishes chan string, closing chan bool) {
	for _, p := range []string{"broth", "bread"} {
		time.Sleep(time.Second)
		dishes <- p
	}
	time.Sleep(time.Second)
	close(closing)
}

func main() {
	dishes := make(chan string)
	closing := make(chan bool)
	go kitchen(dishes, closing)
	for {
		select {
		case p := <-dishes:
			fmt.Println("serving", p)
		case <-closing:
			fmt.Println("kitchen closed")
			return
		}
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-4.json","config":{"etiqueta":"for + select","idea":"main repeats the select. What gets main out of the loop?","titulo":"Until the kitchen closes"}}
```

`for { select { … } }` is the way to see to several channels again and again. `main` receives the broth and the bread through `dishes`, and finishes when `kitchen` closes `closing`: picking up from a closed channel doesn't wait (chapter 16), so that case becomes ready, `main` prints `kitchen closed` and leaves with `return`.

Notice that nothing is handed over through `closing`: **it gets closed**. A value that is handed over is picked up by a single goroutine; when a channel is closed, all the goroutines waiting on it find out at the same time. That's why closing a channel is the way to tell many goroutines that it's over.

### 5 · An empty `select`

```go
package main

import "fmt"

func main() {
	fmt.Println("opening")
	select {}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-5.json","config":{"etiqueta":"select {}","idea":"A select without any cases. What is it waiting for?","titulo":"Nothing to see to"}}
```

`select {}` has no cases, so there's never one that is ready: it waits forever. Here `main` is the only goroutine, and Go detects the deadlock:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [select (no cases)]:
```

It's used on purpose in programs that start goroutines meant to run forever (a server, for example) and don't want `main` to finish.

::::{div}
:class: afondo
### 6 · Two ready at once

:::{tip} Predict
Both shelves have a dish before `main` gets to the `select`. Which case does it go into?
:::

```go
package main

import "fmt"

func main() {
	hot := make(chan string, 1)
	cold := make(chan string, 1)
	hot <- "broth"
	cold <- "salad"
	select {
	case <-hot:
	case <-cold:
	}
	fmt.Println("left on the shelves:", len(hot)+len(cold))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-6.json","config":{"etiqueta":"random","idea":"Both cases are ready. Which one does it pick?","titulo":"Both bells at once"}}
```

If several cases are ready, the `select` **picks one at random**, with the same probability for each: [the Go specification](https://go.dev/ref/spec#Select_statements) says so. It isn't the first one written, or the one that became ready earlier.

In the viewer it picks `<-hot`, and it always will, because the viewer's randomness is fixed. On your computer it may be either one: that's why this program only prints what doesn't change, `left on the shelves: 1`. If you repeat it a thousand times, each case comes up about half of the time.

The randomness is there on purpose: if the `select` always looked at the first case, a channel that always had something would leave the others unattended. If you need to give priority to one of them, you have to write it yourself (exercise 8).

### 7 · Switching a case off: the `nil` channel

:::{tip} Predict
Both kitchens close their channel when they finish. When a channel closes, `main` sets it to `nil`. Why doesn't `main` go around in circles forever?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(dishes []string, seconds int, window chan string) {
	for _, p := range dishes {
		time.Sleep(time.Duration(seconds) * time.Second)
		window <- p
	}
	close(window)
}

func main() {
	hot := make(chan string)
	cold := make(chan string)
	go cook([]string{"broth", "stew"}, 2, hot)
	go cook([]string{"salad"}, 3, cold)
	for hot != nil || cold != nil {
		select {
		case p, ok := <-hot:
			if !ok {
				hot = nil
				continue
			}
			fmt.Println("hot:", p)
		case p, ok := <-cold:
			if !ok {
				cold = nil
				continue
			}
			fmt.Println("cold:", p)
		}
	}
	fmt.Println("both kitchens are done")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/17-select-7.json","config":{"etiqueta":"nil","idea":"When a window closes, main sets it to nil.","titulo":"Windows that close"}}
```

A closed channel is **always** ready: if `main` did nothing about it, it would go into that case again and again, picking up `""` and `ok = false`. That's why, when `ok` is `false`, it sets that channel to `nil`.

A `nil` channel is never ready (chapter 16, exercise 7), so its case is switched off: from then on the `select` only looks at the other one. When both are `nil`, the condition of the `for` no longer holds and `main` prints `both kitchens are done`.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Waiting for the first of several | `select` | `asyncio.wait(tasks, return_when=FIRST_COMPLETED)`, with `asyncio` tasks | there's nothing in the standard library; you need a separate one, such as `crossbeam` and its `select!` |
| Waiting with a limit | `case <-time.After(t):` | `q.get(timeout=t)`, which raises `queue.Empty` | `rx.recv_timeout(t)`, which returns `Err(Timeout)` |
| Looking without waiting | `default:` | `q.get_nowait()` | `rx.try_recv()` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Go, waiting for several things at once is part of the language itself, in one word; in the other two, each case has its own tool.
:::

## Connections

- **History.** In 1975, Edsger Dijkstra published in *Communications of the ACM* [“Guarded commands, nondeterminacy and formal derivation of programs”](https://www.cs.utexas.edu/~EWD/transcriptions/EWD04xx/EWD472.html): commands with a **guard**, a condition, in front of them, and an `if` that picks among the ones whose guard is true, without saying which one if there are several. Three years later, Hoare used those guards in [“Communicating Sequential Processes”](https://www.cis.upenn.edu/~lee/07cis505/Lec/78Hoa.pdf) with something new: the guard could be **picking up from another process**. That's a `select`: each `case` is a guard, and if several hold, it picks any of them.
- **Math.** In chapter 15, waiting for all the tasks to finish took the **maximum** of their times; here, waiting for the first one takes the **minimum**: $\min(2, 1) = 1$ second in section 1. And with two cases ready, each one comes up with probability $\tfrac{1}{2}$: the probability that one of them never comes up in 20 passes is $2 \cdot (\tfrac{1}{2})^{20}$, about two in a million.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"Threads and mpsc channels in Rust, which has no select in its standard library."}
]}
```

## What is still missing

So far, the goroutines don't share anything: they pass each other dishes through channels, and each dish has a single owner at a time. But sometimes it's simpler for all of them to write in **the same** notebook: a running count of the tickets, a map of the tables that are taken. What happens if two goroutines write to the same variable at the same time?

## Exercises

1. **Three windows.** Add a third one to section 1, `desserts`, with a flan that takes 3 seconds. What changes in the `select` and in the `for`? In what order do they come out?

2. **Predict.** In section 2, the broth now takes 1 second. What does it print?

3. **The leak.** In section 2, `cook` is left waiting forever for someone to pick up the broth. Fix it by changing a single line of `main`.

4. **Handing over without waiting.** What does it print?

   ```text
   shelf := make(chan string, 1)
   for _, p := range []string{"broth", "bread"} {
       select {
       case shelf <- p:
           fmt.Println("putting down", p)
       default:
           fmt.Println("the shelf is full:", p, "waits")
       }
   }
   ```

5. **Counting with a limit.** A goroutine hands over a dish every second and never stops. Write a `main` that counts the dishes that arrive in 3 and a half seconds, with a single `time.After` before the `for`, and prints the total.

6. **Predict.** What does it print, and what happens after that?

   ```text
   go func() {
       time.Sleep(time.Second)
       fmt.Println("kitchen: ready")
   }()
   select {}
   ```

::::{div}
:class: afondo
7. **The timer inside the loop.** `kitchen` hands over a dish every second, 5 in all, and after that it doesn't hand over any more. How long does each version take to print `it's over`?

   ```text
   // version A
   for {
       select {
       case p := <-dishes:
           fmt.Println("serving", p)
       case <-time.After(2 * time.Second):
           fmt.Println("it's over")
           return
       }
   }
   ```

   Version B is just the same, but with `limit := time.After(2 * time.Second)` before the `for` and `case <-limit:` inside it.

8. **Priority.** `urgent` and `normal` are two channels. Write a function that, if both of them have something, always picks up from `urgent` first. (Hint: two `select`s, one of them with `default`.)
::::

## Answers

1. A third `case p := <-desserts:` in the `select`, and `for range 3`. Out come the salad (1 s), the broth (2 s) and the flan (3 s).

2. `serving broth`: the broth arrives at second 1, before the timer.

3. `hot := make(chan string, 1)`. With a slot on the shelf, `cook` leaves the broth there and finishes, even if nobody ever picks it up. The channel, with the broth inside, is cleaned up by the collector when nobody uses it.

4. `putting down broth` and `the shelf is full: bread waits`. The first dish fits; the second one doesn't, and `default` keeps `main` from getting stuck.

5. For example:

   ```text
   limit := time.After(3500 * time.Millisecond)
   n := 0
   for {
       select {
       case <-dishes:
           n++
       case <-limit:
           fmt.Println(n)
           return
       }
   }
   ```

   It prints `3`: dishes arrive at seconds 1, 2 and 3, and the timer goes off at 3.5.

6. `kitchen: ready` after one second, and then `fatal error: all goroutines are asleep - deadlock!`. While the other goroutine is asleep, something can still happen; when it finishes, there's nobody left, and the `select {}` in `main` is a deadlock.

7. A, 7 seconds: each pass makes a **new** `time.After` and, since a dish arrives every second, the 2-second timer doesn't get to go off until the dishes stop arriving: 5 + 2. B, 2 seconds: there's a single timer, and it goes off after 2 seconds even if dishes are still arriving.

8. For example:

   ```text
   func pickUp(urgent, normal chan string) string {
       select {
       case p := <-urgent:
           return p
       default:
       }
       select {
       case p := <-urgent:
           return p
       case p := <-normal:
           return p
       }
   }
   ```

   The first `select` only looks at `urgent`, and with `default` it doesn't wait. If there was nothing urgent, the second one waits for both.
