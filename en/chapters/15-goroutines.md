---
title: Goroutines
subtitle: Start it, then wait
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

A ticket comes in: broth, sautéed vegetables and toast. A single cook could only do it all in a row: the broth, which takes three minutes; then the vegetables, one; then the bread, two. Six minutes.

But that isn't what the head chef does. She calls out “fire the broth!”, “fire the vegetables!”, “fire the bread!”, and somebody starts on each thing. She doesn't stand there watching: she goes back to her own work. And before sending the order out, she **waits** until everything is there. It takes three minutes, as long as the slowest dish.

## The question

How do you tell a program “do this, and don't wait for me”? And afterward, how does the program know that everything it asked for is done?

## The idea

A **goroutine** is a function that gets going and keeps running on its own, while whoever started it moves on to something else. You start it by putting the word `go` in front of the call. `main` is a goroutine too: the first one.

| You write | What it means |
|---|---|
| `go cook("broth")` | fire! `cook` starts, and `main` doesn't wait for it |
| `var wg sync.WaitGroup` | a counter of what is left to finish |
| `wg.Add(3)` and `defer wg.Done()` | “3 to go” and, in each one, “one less” |
| `wg.Wait()` | waits until there are none left |
| `wg.Go(func() { … })` | since Go 1.25: adds one, starts the function and takes one off when it finishes |

## Building it

### 1 · Starting without waiting

:::{tip} Predict
The broth takes 2 seconds. `main` starts `cook` and prints. What do you see in the terminal?
:::

```go
package main

import (
	"fmt"
	"time"
)

func cook(dish string) {
	time.Sleep(2 * time.Second)
	fmt.Println("ready:", dish)
}

func main() {
	go cook("broth")
	fmt.Println("we're closed!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-1.json","config":{"etiqueta":"go","idea":"cook does get to exist, but does it get to print anything?","titulo":"Fire the broth!"}}
```

It only prints `we're closed!`. The line `go cook("broth")` creates the goroutine and leaves it **ready** to start, but `main` doesn't wait for it: it moves on, prints and finishes. And when `main` finishes, the whole program is over, with all of its goroutines, whether they've done their work or not.

Even if the broth took no time at all, it would be the same: `main` doesn't wait for anybody. Without the `time.Sleep`, on your computer, with several processors, you'd see `ready: broth` now and then, if another processor had time to start it, and other times you wouldn't. Nobody promises it.

### 2 · Waiting by guesswork

One way to give it time is to have `main` sleep for a while:

```go
package main

import (
	"fmt"
	"time"
)

func cook(dish string) {
	time.Sleep(2 * time.Second)
	fmt.Println("ready:", dish)
}

func main() {
	go cook("broth")
	time.Sleep(3 * time.Second)
	fmt.Println("we're closed!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-2.json","config":{"etiqueta":"time.Sleep","idea":"Look at the clock: while they're both asleep, nobody does anything.","titulo":"By guesswork"}}
```

It works: `cook` finishes after 2 seconds, and `main` wakes up after 3. But it's guesswork. If the broth took 4, `main` wouldn't wait for it; if it took 1, `main` would waste 2 seconds doing nothing. `main` needs to know **when** the work is done, not to guess.

The viewer has a simulated clock, like the one in the Go Playground: the seconds don't really go by, they jump to the moment when someone has to wake up.

### 3 · Counting what is left

`sync.WaitGroup` is a counter. You tell it how many things are left, each goroutine takes one off when it finishes, and `Wait` waits for it to reach zero.

:::{tip} Predict
Broth, 3 seconds; vegetables, 1; bread, 2. In what order do they come out? How long does the whole thing take?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cook(dish string, seconds int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(seconds) * time.Second)
	fmt.Println("ready:", dish)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	go cook("broth", 3, &wg)
	go cook("vegetables", 1, &wg)
	go cook("bread", 2, &wg)
	wg.Wait()
	fmt.Println("dinner is served!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-3.json","config":{"etiqueta":"WaitGroup","idea":"main waits at wg.Wait() until each of the three has taken one off.","titulo":"The whole ticket"}}
```

They come out in order of how long they take: `vegetables` at second 1, `bread` at 2 and `broth` at 3. And `dinner is served!` right after that. The whole thing takes **3 seconds**, not 6: while the broth is boiling, the vegetables and the bread get done.

Notice two things. `wg` is passed with `&` (chapter 9): all three goroutines have to take one off the same counter, not off copies of it. And `defer wg.Done()` (chapter 5) does that at the end, whatever happens inside.

### 4 · Starting and counting at the same time

Counting by hand has its risks: `wg.Add(3)` says three and four are started, or one of them forgets its `Done`. Since Go 1.25, `wg.Go` does all three things at once: it adds one, starts the function in a new goroutine and takes one off when it finishes.

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

type Ticket struct {
	Dish    string
	Seconds int
}

func main() {
	tickets := []Ticket{{"broth", 3}, {"vegetables", 1}, {"bread", 2}}
	var wg sync.WaitGroup
	for _, c := range tickets {
		wg.Go(func() {
			time.Sleep(time.Duration(c.Seconds) * time.Second)
			fmt.Println("ready:", c.Dish)
		})
	}
	wg.Wait()
	fmt.Println("dinner is served!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-4.json","config":{"etiqueta":"wg.Go","idea":"Each goroutine takes along the c of its own pass, as in chapter 13.","titulo":"Three tickets, one loop"}}
```

It's the same ticket, without counting by hand. The functions without a name from chapter 13 are back: each one takes along the `c` of its own pass, and that's why each goroutine makes its own dish. Before Go 1.22, with a single `c` for the whole loop, all three would have made the bread.

The goroutines are called `goroutine 1`, `goroutine 2`… because they aren't started by any line of the program with `go`: `wg.Go` starts them internally.

### 5 · When it never comes

:::{tip} Predict
`wg.Add(3)`, but only two are started. What happens at `wg.Wait()`?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cook(dish string, seconds int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Duration(seconds) * time.Second)
	fmt.Println("ready:", dish)
}

func main() {
	var wg sync.WaitGroup
	wg.Add(3)
	go cook("broth", 2, &wg)
	go cook("bread", 1, &wg)
	wg.Wait()
	fmt.Println("dinner is served!")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-5.json","config":{"etiqueta":"deadlock","idea":"After the two dishes, the counter stays at 1, and there's nobody left who could take it off.","titulo":"The missing dish"}}
```

Both dishes come out, the bread at second 1 and the broth at 2, and the counter goes from 3 down to 1. `main` keeps waiting for the third one, which nobody is going to make. Go notices that **all** the goroutines are waiting and none of them can wake up another, and it stops the program with `fatal error: all goroutines are asleep - deadlock!`.

It's a standstill: a `deadlock`. Go sees it here because there's nobody left; in a bigger program, where other goroutines are still alive, it would go on waiting forever without a warning. You'll see that in chapter 19.

::::{div}
:class: afondo
### 6 · What gets written down at the start

:::{tip} Predict
`main` changes `dish` right after starting the goroutine, before it begins. What does it cook?
:::

```go
package main

import (
	"fmt"
	"sync"
)

func cook(dish string, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("ready:", dish)
}

func main() {
	var wg sync.WaitGroup
	dish := "broth"
	wg.Add(1)
	go cook(dish, &wg)
	dish = "bread"
	wg.Wait()
	fmt.Println("in main, dish is", dish)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-6.json","config":{"etiqueta":"arguments","idea":"By the time cook gets started, dish is already bread in main. What about in cook?","titulo":"The written ticket"}}
```

It prints `ready: broth`. As with `defer` in chapter 5, the arguments of a call with `go` are worked out **on the line with the `go`**, and the goroutine takes a copy of them along: it's the ticket written down on paper. If `main` changes `dish` afterward, the goroutine never finds out.

A function without a name that used the `dish` outside it, on the other hand, would be using the variable itself (chapter 13), the one in `main`, which `main` changes while the other goroutine reads it. That has a name, **data race**, and it's chapter 18 (you'll see it in exercise 7).

### 7 · A panic stops everything

```go
package main

import (
	"fmt"
	"sync"
)

func cook(dishes []string, i int, wg *sync.WaitGroup) {
	fmt.Println("ready:", dishes[i])
	wg.Done()
}

func main() {
	defer func() {
		fmt.Println("main recovers:", recover())
	}()
	var wg sync.WaitGroup
	wg.Add(1)
	go cook([]string{"broth", "bread"}, 5, &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/15-goroutines-7.json","config":{"etiqueta":"panic","idea":"main has its recover, but the panic isn't its own.","titulo":"The cook who goes down"}}
```

`dishes[5]` panics inside `cook`. `main` has a `recover` in its `defer` (chapter 12), but it doesn't help: a `recover` only stops the panics **of its own goroutine**. Nobody catches the one in `cook`, and it stops the whole program, including `main`, which was still waiting at `wg.Wait()`. `main recovers:` never gets printed.

That's why, if a goroutine can panic, the `recover` has to be inside it.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Starting something that runs by itself | `go f(x)` | `threading.Thread(target=f).start()` | `thread::spawn(\|\| f(x))` |
| What you start | a goroutine, which belongs to Go | an operating system thread | an operating system thread |
| Waiting | `wg.Wait()` | `t.join()` | `h.join()` |
| Several at the same time on several processors | yes | not with the usual Python: its GIL lets only one thread run at a time (there's a separate version, without the GIL, where they can) | yes |
| A panic in one of them | stops the whole program | only that thread ends | only that thread ends: `join` returns the error |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, an exception in a thread prints its error and the rest of the program goes on; in Rust, `h.join()` returns `Err` and whoever is waiting decides what to do.
:::

## Connections

- **History.** Until Go 1.5, in 2015, Go programs used [a single processor by default](https://go.dev/doc/go1.5): all the goroutines took turns on it, as in the viewer. Since then, they use every processor there is. And since Go 1.25, if the program runs in a container that has been given fewer processors, it uses only those.
- **History, again.** In January 2012, Rob Pike gave a talk called [“Concurrency is not parallelism”](https://go.dev/talks/2012/waza.slide). Concurrency is organizing the work in parts that can each move forward on their own; parallelism is really doing several of them at the same time. The viewer uses a single processor: there's no parallelism, and even so the whole ticket takes 3 seconds, not 6. That's concurrency.
- **Math.** A single cook takes the **sum** of the times: $3 + 1 + 2 = 6$. Three who don't have to wait for each other take the **maximum**: $\max(3, 1, 2) = 3$. If one task needs the result of another, that no longer works: you have to add up the times in that chain. Whatever takes longest calls the tune.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"Operating system threads, and a compiler that won't let you share what can't be shared."},
{"libro":"julia","ruta":"/chapters/parallelism","texto":"Tasks and threads to use every processor in a big calculation."}
]}
```

## What is still missing

The goroutines in this chapter do their work and print it in the terminal. But what if the head chef needs to **receive** what each one cooks, the actual broth, to put it on a plate? A goroutine doesn't return anything: `go f(x)` has no result. How does one goroutine pass something to another?

## Exercises

1. **One more.** Add a salad of 1 second to section 3. What do you have to change, besides the line with `go`? How long does the whole thing take?

2. **Predict.** What does it print? How long does it take?

   ```text
   var wg sync.WaitGroup
   wg.Add(2)
   go cook("broth", 2, &wg)
   go cook("bread", 2, &wg)
   wg.Wait()
   ```

3. **Without the `&`.** If `cook` receives `wg sync.WaitGroup`, without a pointer, and is called with `cook("broth", 3, wg)`, what happens? (Hint: chapter 9.)

4. **With `wg.Go`.** Rewrite section 3 with `wg.Go` and without `Add` or `Done`, changing no more of `cook` than you need to.

5. **Predict.** How long does it take, with the clock in the viewer?

   ```text
   for i := 1; i <= 5; i++ {
       wg.Go(func() { time.Sleep(time.Duration(i) * time.Second) })
   }
   wg.Wait()
   ```

6. **One too many.** What happens if you write `wg.Add(2)` and start three goroutines that do `wg.Done()`?

::::{div}
:class: afondo
7. **A function without a name.** In section 6, change `go cook(dish, &wg)` to this. What does it print?

   ```text
   go func() {
       defer wg.Done()
       fmt.Println("ready:", dish)
   }()
   ```

8. **The `recover` where it belongs.** Fix section 7 so that the program doesn't stop: have `cook` catch its own panic and print `cook recovers: …`. Watch out for `wg.Done()`: does it ever get done?
::::

## Answers

1. You have to change `wg.Add(3)` to `wg.Add(4)`: otherwise, `Wait` would stop waiting too soon (or the counter would go below zero, which is a panic). The whole thing still takes 3 seconds, which is how long the broth takes.
2. `ready: broth` and `ready: bread`, both of them after 2 seconds, in an order that nobody promises: either one can come out first. It takes 2 seconds.
3. Each goroutine would receive **a copy** of the counter, and would take one off its own copy. The one in `main` would stay at 3, and `Wait` would wait forever: `deadlock`. `go vet` warns you: `passes lock by value`.
4. For example:

   ```text
   func cook(dish string, seconds int) {
       time.Sleep(time.Duration(seconds) * time.Second)
       fmt.Println("ready:", dish)
   }

   var wg sync.WaitGroup
   wg.Go(func() { cook("broth", 3) })
   wg.Go(func() { cook("vegetables", 1) })
   wg.Go(func() { cook("bread", 2) })
   wg.Wait()
   ```

5. 5 seconds, which is how long the slowest one takes. Each function takes along its own `i` (from 1 to 5).
6. It depends on who gets there first. `main` only waits for two: if it finishes before the third `Done`, the third dish may be lost, and nobody says a word. If the third `Done` gets there in time, it leaves the counter at −1, and the program panics: `sync: negative WaitGroup counter`.

::::{div}
:class: afondo
7. With a single processor, as in the viewer, `ready: bread`: the function without a name takes along `main`'s variable and, by the time the function gets started, that variable is already `"bread"`. But on your computer that isn't promised: the goroutine can start on another processor before `main` changes `dish`, and print `broth`. It's a data race, and `go run -race program.go` finds it: `WARNING: DATA RACE`.
8. For example:

   ```text
   func cook(dishes []string, i int, wg *sync.WaitGroup) {
       defer wg.Done()
       defer func() {
           if r := recover(); r != nil {
               fmt.Println("cook recovers:", r)
           }
       }()
       fmt.Println("ready:", dishes[i])
   }
   ```

   `wg.Done()` has to move to a `defer`: if it stays after the line that panics, it never gets done, and `main` would wait forever (a deadlock). It prints `cook recovers: runtime error: index out of range [5] with length 2` and, when `main` finishes, `main recovers: <nil>`.
::::
