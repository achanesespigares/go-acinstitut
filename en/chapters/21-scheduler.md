---
title: The scheduler
subtitle: Who is cooking at any given moment
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In the kitchen there are many open tickets and few burners. A ticket only moves forward when someone has it on a burner; in the meantime, it waits on the rail next to the burner, in order. If a ticket has to wait for the oven to heat up, it's set aside, and the burner is left for another one. And the one who hands out the work is the head chef, who looks at the rails and decides what comes next.

In Go, the tickets are the goroutines, and the head chef is the **scheduler**: a part of the runtime, the code that Go puts into every executable (chapter 1).

## The question

A Go server can have a hundred thousand goroutines alive on a computer with 8 cores. Who decides which goroutine works at any given moment, and on which core? Why does a goroutine cost so little?

## The idea

Go's scheduler works with three pieces, each of them called by a letter:

| Letter | What it is | In the kitchen |
|---|---|---|
| **G** | a goroutine: its stack and how far it has gotten | a ticket |
| **M** | an operating system thread (*machine*) | a flesh-and-blood cook |
| **P** | a logical processor: the permission to run Go code, with its queue of goroutines that are ready | a burner with its rail |

A goroutine only moves forward when an M has it on a P: a cook, with the ticket on a burner. There are as many Ps as `GOMAXPROCS` says, which by default is the number of cores. There are many goroutines, few Ps, and as many Ms as it takes.

The rules of this chapter fit in three lines:

- **Waiting doesn't take up the burner.** A goroutine that is waiting (for a channel, a lock, the clock) leaves its P free for another one.
- **Working does.** A goroutine that works without waiting keeps the burner until it finishes, until it gives the burner up or until Go takes it away.
- **Each burner has its own queue**, and there's also a **global** one, for the whole kitchen.

In this chapter, all the programs start with `runtime.GOMAXPROCS(1)`: a single burner, so that you can see the whole queue. And above the goroutines, the viewer shows who is on the burner, the burner's queue and the global one.

## Building it

### 1 · One burner, three tickets

:::{tip} Predict
`main` starts three goroutines, one after another: broth, stew and bread. There's only one burner. In what order do they print?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cook(dish string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("ready:", dish)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(3)
	go cook("broth", &wg)
	go cook("stew", &wg)
	go cook("bread", &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/21-planificador-1.json","config":{"etiqueta":"the queue","idea":"Three goroutines and a single burner.","titulo":"Whose turn is it?","nombres":{"cook":"broth","cook 2":"stew","cook 3":"bread"}}}
```

It prints bread, broth and stew: the last one to arrive goes first. A `go` doesn't get the new goroutine running: it puts it in the burner's queue. But in a special place, the first one, which in the runtime is called `runnext`: the new one **cuts in line**, and the one that was there goes to the back of the queue (steps 6 and 7). Meanwhile, `main` keeps the burner, until it's left waiting at `wg.Wait()` (step 8). Only then does another one get its turn: `bread`, the one that had cut in.

Why does the new one cut in? Because very often the goroutine that has just been started (or woken up) is the one that will be needed right away: the other half of a pair passing things to each other through a channel. That way they work one after the other, as if they were a single one (you'll see it in section 5).

Careful, though: Go **doesn't promise** this order. It's how the scheduler works today, with a single burner. With several, another burner could take the broth and start at the same time.

### 2 · Giving up the burner: `runtime.Gosched`

:::{tip} Predict
Two goroutines stir their pot twice, and after each turn they call `runtime.Gosched()`. In what order do they print?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func stir(dish string, wg *sync.WaitGroup) {
	defer wg.Done()
	for turn := 1; turn <= 2; turn++ {
		fmt.Println(dish, turn)
		runtime.Gosched()
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)
	go stir("broth", &wg)
	go stir("stew", &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/21-planificador-2.json","config":{"etiqueta":"Gosched","idea":"Two goroutines that give up the burner to each other.","titulo":"Your turn","nombres":{"stir":"broth","stir 2":"stew"}}}
```

They take turns: stew 1, broth 1, stew 2 and broth 2. `runtime.Gosched()` gives up the burner without waiting for anything: the goroutine is still ready, but it gets in line. And not in the burner's queue, but in the **global** one, for the whole kitchen (step 11). At step 15 the burner's queue is empty, and the burner goes to look for work in the global one: it takes `stew` and, while it's at it, it also brings `broth` over to its own queue.

A burner looks at the global queue when its own is empty, and also every 61 turns even if it has work, so that no goroutine stays there forever. In a real program you almost never need `Gosched`: the scheduler already hands out turns on the burner on its own.

### 3 · Waiting doesn't take up the burner

:::{tip} Predict
Two cooks put something on the heat and wait 1 second each, and another goroutine washes the dishes. With a single burner, how long does the whole thing take? Look at the clock.
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func wash(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("dishes washed")
}

func cook(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Second)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(3)
	go wash(&wg)
	go cook(&wg)
	go cook(&wg)
	wg.Wait()
	fmt.Println("all done")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/21-planificador-3.json","config":{"etiqueta":"waiting","idea":"Sleeping doesn't take up the burner.","titulo":"While the broth is cooking","nombres":{"cook":"cook 1","cook 2":"cook 2"}}}
```

It takes **1 second**, not 2. At step 10, `cook 2` goes to sleep and leaves the burner: next up is `wash`. A goroutine that is waiting isn't in any queue. It's set aside, and when what it was waiting for arrives (here, the clock), it goes back to the queue. The same thing happens when it waits for a channel, a lock or a message from the network. That's why a Go server can have a hundred thousand goroutines waiting for its customers with just a few burners: almost all of them are waiting, and waiting takes up nothing.

And they cost little. A goroutine's stack starts at **2 KB** and grows if it needs to (chapter 5). A system thread's stack is reserved in full when the thread is created: on Linux, whatever `ulimit -s` says, which is usually 8 MB. With 100,000 goroutines waiting on a channel, each stack takes up between 2 and 3 KB (checked).

### 4 · Working does take it up

:::{tip} Predict
`beat` goes around a loop three times, without waiting for anything. `chop` is ready from the beginning. When can it chop?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func chop(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("chopped")
}

func beat(wg *sync.WaitGroup) {
	defer wg.Done()
	turns := 0
	for i := 0; i < 3; i++ {
		turns++
	}
	fmt.Println("beaten:", turns)
}

func main() {
	runtime.GOMAXPROCS(1)
	var wg sync.WaitGroup
	wg.Add(2)
	go chop(&wg)
	go beat(&wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/21-planificador-4.json","config":{"etiqueta":"working","idea":"A loop that doesn't wait for anything.","titulo":"Beating without letting go"}}
```

Only when `beat` finishes. From step 7 to step 16, `chop` is ready, first in the queue, and it can't do anything: there's only one burner, and `beat` doesn't let go of it, because it doesn't wait for anything.

With three passes it doesn't matter. With a billion, it does. That's why, since Go 1.14, Go **takes the burner away** from a goroutine that has had it for more than 10 milliseconds in a row, even if it's in a loop without any calls (this is called *preemption*): it interrupts it with a system signal and sends it to the global queue, like a `Gosched`. Before Go 1.14, a loop like that could leave all the others without a burner forever.

The viewer doesn't see preemption. In a real Go program, the one who watches the clock is a guard in the runtime, `sysmon`, and here it's switched off so that the traces always come out the same. But you can see it on your own computer: with `GODEBUG=asyncpreemptoff=1`, which switches it off, a `for {}` leaves the program hanging (exercise 8).

::::{div}
:class: afondo
### 5 · Whoever wakes up cuts in line

:::{tip} Predict
`main` hands over an order through an unbuffered channel to `kitchen`, which hasn't started yet. Which is printed first, `bar clean` or `cooking broth`? And when does `main` print?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"sync"
)

func kitchen(orders chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	p := <-orders
	fmt.Println("cooking", p)
}

func clean(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("bar clean")
}

func main() {
	runtime.GOMAXPROCS(1)
	orders := make(chan string)
	var wg sync.WaitGroup
	wg.Add(2)
	go kitchen(orders, &wg)
	go clean(&wg)
	orders <- "broth"
	fmt.Println("order delivered")
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/21-planificador-5.json","config":{"etiqueta":"waking up","idea":"A pair passing an order to each other.","titulo":"Passing the turn hand to hand"}}
```

`main` wants to hand over the order, but nobody is picking it up yet: it's left waiting (step 8). Next up is `clean`, the one that had cut in, and then `kitchen`. `kitchen` picks up the broth, and `main` wakes up. And since it has just woken up, it **cuts in line** (step 13): it will get its turn as soon as `kitchen` leaves the burner, before anybody else in the queue. It's the `runnext` from section 1 all over again: whoever wakes up another goroutine puts it first, so that the pair can go on working together.

**With several burners.** Each P has its own queue, of up to 256 goroutines, plus the place for the one that cuts in. When a burner runs out of work, it looks for some in this order: in its own queue, in the global one, in the network (the goroutines whose message has already arrived) and, last of all, it **steals** half of another burner's queue (*work stealing*). And when a goroutine makes a system call that takes a while (reading a disk, for example), its M is blocked along with it; if more than 20 microseconds go by, `sysmon` takes the P away from it and gives it to another M. That's why there can be more threads than burners.

You can watch the scheduler at work with `GODEBUG=schedtrace=1000`, which prints one line per second. With four goroutines in a `for {}`, on a computer with 2 cores:

```text
SCHED 1007ms: gomaxprocs=2 idleprocs=0 threads=5 spinningthreads=0 needspinning=1 idlethreads=2 runqueue=1 [ 0 1 ] schedticks=[ 53 53 ]
```

Two burners (`gomaxprocs=2`), neither of them free, one goroutine in the global queue (`runqueue=1`), 0 and 1 in the queues of each burner, and 53 turns handed out on each one during the first second: preemption, at work.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| What you start | a goroutine: many of them, spread over a few system threads | `threading.Thread`: a system thread | `thread::spawn`: a system thread (1:1 model) |
| How many run at the same time | `GOMAXPROCS`, the cores | one, because of the GIL (except in the version without the GIL) | as many as there are cores |
| Lightweight tasks | goroutines again | `asyncio`: coroutines on a single thread, which only yield at an `await` | `async`, with a separate runtime, such as tokio |
| Giving up your turn | `runtime.Gosched()` | `await asyncio.sleep(0)` | `thread::yield_now()` |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** The P was proposed by Dmitry Vyukov in the “Scalable Go Scheduler Design Doc”, from May 2, 2012: a logical processor with its own queue and, on top of that, a scheduler that steals work. Preemption of loops without calls arrived in Go 1.14 ([release notes](https://go.dev/doc/go1.14#runtime)). And since Go 1.25, on Linux, `GOMAXPROCS` takes into account the container's CPU limit, if there is one, and updates itself if it changes ([release notes](https://go.dev/doc/go1.25#runtime)).
- **Stealing work.** The idea that whoever runs out of work should steal some, instead of waiting to be given it, was analyzed by Robert Blumofe and Charles Leiserson in “Scheduling multithreaded computations by work stealing” (*Journal of the ACM* 46(5), September 1999, [DOI](https://doi.org/10.1145/324133.324234)): they proved that it spreads the work well with little communication.
- **Math.** More burners isn't always faster. If a part $p$ of the work can be split up and the rest can't, with $n$ burners the most you gain is $S(n) = \dfrac{1}{(1-p) + p/n}$: **Amdahl's law** (Gene Amdahl, 1967). With $p = 0.9$ and 8 burners, $S = 1/(0.1 + 0.1125) \approx 4.7$, not 8. And with infinitely many burners, never more than $1/(1-p) = 10$.
- **Back of the envelope.** 100,000 goroutines, at 2 KB of stack each, come to about 200 MB. 100,000 system threads, with 8 MB of reserved stack each, come to about 800 GB of reserved memory.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"In Rust, each thread from the standard library is a system thread (1:1 model): the one who decides who works is the operating system, not a scheduler of its own."}
]}
```

## What is still missing

In section 3, the goroutines finish and disappear, along with their stack. But everything they stored on the heap (chapter 9) stays there, and in Go nobody writes a `free`. Who collects what nobody uses anymore, and how does it know that nobody uses it? It's the **garbage collector**, which walks the graph of pointers that chapter 9 promised.

## Exercises

1. **Predict.** In section 1 there are four tickets, started in this order: broth, stew, bread and dessert. In what order do they print?

2. **Predict.** In section 2, someone takes out `runtime.Gosched()`. In what order do they print?

3. **Predict.** In section 3 there are 1000 cooks, and each one sleeps for 1 second. With a single burner, how long does it take?

4. **Predict.** In section 4, `runtime.GOMAXPROCS(1)` becomes `runtime.GOMAXPROCS(2)`. What changes?

5. **Count goroutines.** Start 1000 goroutines that sleep for 1 second and print `runtime.NumGoroutine()` right after that. What does it print?

6. **Do the math.** There are 1000 tasks that work for 10 milliseconds each, without waiting for anything, and `GOMAXPROCS` is 4. How long does the whole thing take, at the very least? And with 8?

::::{div}
:class: afondo
7. **With one slot.** In section 5, `orders` becomes `make(chan string, 1)`. In what order do they print?

8. **Without preemption.** With a single burner, `main` starts a goroutine with an empty `for {}`, sleeps for 100 milliseconds and prints `main goes on`. What happens? And with `GODEBUG=asyncpreemptoff=1`?
::::

## Answers

1. `dessert`, `broth`, `stew` and `bread`. The last one cuts in; the rest, in the order in which they got to the queue.

2. `stew 1`, `stew 2`, `broth 1` and `broth 2`. Without giving up the burner, `stew` (the one that cut in) goes around its loop twice in a row, and then `broth` gets its turn.

3. 1 second. Sleeping doesn't take up the burner: all 1000 sleep at the same time.

4. With two burners, `chop` and `beat` can work at the same time, each on its own burner, and the order of what they print is no longer guaranteed.

5. `1001`: the 1000 that are asleep and `main`.

6. 2.5 seconds at the very least: each burner does $\lceil 1000/4 \rceil = 250$ tasks of 10 ms (chapter 20). With 8, 1.25 seconds. That's the minimum: it takes a perfect split, with nothing else running.

7. `order delivered`, `bar clean` and `cooking broth`. With one slot, `main` leaves the order in the channel without waiting for anybody, keeps the burner and prints; only when it's left waiting at `wg.Wait()` do the others get their turn.

8. It prints `main goes on`: after 10 ms, Go takes the burner away from the loop, and `main` wakes up on time. With `GODEBUG=asyncpreemptoff=1` the program is left hanging: the loop never lets go of the burner, and `main` never gets another turn. With `timeout 5`, it ends after 5 seconds with code 124.
