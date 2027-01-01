---
title: Patterns
subtitle: Splitting up the work
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

On a Saturday night a sack of potatoes comes into the kitchen, and the kitchen already knows how to split it up. It can set up a **line of stations**: one brings, another peels and another chops, and each one passes the potato to the next. Or it can put **several cooks** to work peeling from the same sack at the same time.

Dishes come to the pass from the hot kitchen and from the cold one, and a single waiter picks them all up. There are only two ovens, and the pizzas line up to go in. And if somebody finds a rotten potato, they say so, and everybody stops.

They're recipes for organizing, not for food: they work for any dish.

## The question

All the pieces are here now: goroutines, channels, `select`, `sync.WaitGroup`, locks and contexts. How do you put them together to split up a big job among many goroutines, without losing anything, without getting the results out of order and without leaving any of them stuck?

## The idea

There are a few ways of putting them together that come up again and again: the **patterns** of concurrency. Each one is a way of connecting goroutines with channels.

| Pattern | In the kitchen | In Go |
|---|---|---|
| *pipeline* | bring → peel → chop | each stage is a goroutine that picks up from one channel and hands over through another |
| *fan-out* (splitting up) | several cooks peel from the same sack | several goroutines pick up from the same channel |
| *fan-in* (merging) | one waiter picks up from two kitchens | several inputs pour into a single channel |
| semaphore | there are only 2 ovens | a channel with 2 slots: to go in, you leave a token |
| generator | the ticket dispenser | a function that returns a channel and keeps filling it |
| results in order | each ticket in its own box | each goroutine writes to its own index of a *slice* |
| the first error stops them all | the rotten potato | `context.WithCancelCause`, from chapter 19 |

And one rule that holds for all of them: **each channel is closed by whoever hands over through it**, and only once there's nothing left to hand over (chapter 16). That way, whoever picks up knows that nothing else is going to come.

## Building it

### 1 · The line of stations: a *pipeline*

:::{tip} Predict
Each stage is a function that starts a goroutine and returns its output channel. In what order does `main` print the two vegetables? Can `peel` start on the carrot before `main` has printed the potato?
:::

```go
package main

import "fmt"

func bring(vegetables ...string) <-chan string {
	out := make(chan string)
	go func() {
		for _, v := range vegetables {
			out <- v
		}
		close(out)
	}()
	return out
}

func peel(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		for v := range in {
			peeled := v + " peeled"
			out <- peeled
		}
		close(out)
	}()
	return out
}

func chop(in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		for v := range in {
			chopped := v + " and chopped"
			out <- chopped
		}
		close(out)
	}()
	return out
}

func main() {
	for v := range chop(peel(bring("potato", "carrot"))) {
		fmt.Println(v)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-1.json","config":{"etiqueta":"pipeline","idea":"Three stages in a chain. Do they work at the same time?","titulo":"Bring, peel, chop","nombres":{"goroutine 1":"bring","goroutine 2":"peel","goroutine 3":"chop"}}}
```

Each stage picks up from one channel, does its part and hands over through another: `bring` hands over to `peel`, `peel` to `chop`, and `chop` to `main`. The three functions don't do the work: they **set it up**. They start their goroutine and, right away, return the output channel, of type `<-chan string`: a channel for picking up only (chapter 16). That's why the line in `main` reads like the chain itself: `chop(peel(bring(...)))`.

The stages work at the same time, each one on a different vegetable. At step 28, `peel` is already handing over the peeled carrot, and `main` hasn't printed the potato yet: it does so at step 30.

At the end, the closing runs down the chain like a row of dominoes. `bring` closes its channel, and that ends the `for` in `peel`, which closes its own; that ends the one in `chop`, which closes its own; and that ends the one in `main`.


### 2 · Splitting up: *fan-out*

:::{tip} Predict
There are 6 potatoes and 3 cooks, and peeling a potato takes one second. How long does the whole thing take? Look at the clock in the viewer.
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func cook(potatoes <-chan int, peeled chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range potatoes {
		time.Sleep(time.Second)
		peeled <- p
	}
}

func main() {
	potatoes := make(chan int, 6)
	for p := range 6 {
		potatoes <- p
	}
	close(potatoes)
	peeled := make(chan int, 6)
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go cook(potatoes, peeled, &wg)
	}
	wg.Wait()
	fmt.Println(len(peeled), "potatoes peeled")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-2.json","config":{"etiqueta":"fan-out","idea":"Six potatoes, three cooks, a single sack.","titulo":"All from the same sack","nombres":{"cook":"cook 1"}}}
```

The three cooks pick up from the same channel, `potatoes`, and each potato goes to just one of them: a channel splits up, it doesn't copy. Each cook peels two potatoes, at the same time as the others, and it's all done after **2 seconds**, not 6. When the channel is closed and empty, the `for` of each cook ends, and its `defer wg.Done()` takes one off.

In the first line of `cook`, the arrows say what it does with each channel: from `potatoes` (`<-chan int`) it only picks up, and through `peeled` (`chan<- int`) it only hands over. If it got the direction wrong, the program wouldn't compile.


### 3 · Merging: *fan-in*

:::{tip} Predict
The hot kitchen puts out a dish every 2 seconds (broth and stew), and the cold one puts one out every 3 (salad and gazpacho). `merge` pours both of them into a single channel. In what order do they get to the pass?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func kitchen(dishes []string, seconds int) <-chan string {
	out := make(chan string)
	go func() {
		for _, p := range dishes {
			time.Sleep(time.Duration(seconds) * time.Second)
			out <- p
		}
		close(out)
	}()
	return out
}

func merge(inputs ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, e := range inputs {
		wg.Go(func() {
			for p := range e {
				out <- p
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

func main() {
	hot := kitchen([]string{"broth", "stew"}, 2)
	cold := kitchen([]string{"salad", "gazpacho"}, 3)
	for p := range merge(hot, cold) {
		fmt.Println("at the pass:", p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-3.json","config":{"etiqueta":"fan-in","idea":"Two kitchens, a single pass.","titulo":"One waiter for two kitchens","nombres":{"goroutine 1":"hot kitchen","goroutine 2":"cold kitchen","goroutine 3":"from the hot one","goroutine 4":"from the cold one","goroutine 5":"closer"}}}
```

`merge` starts one goroutine for each input, with `wg.Go` (chapter 15), and all of them pour into the same channel, `out`. The dishes arrive in the order in which they leave their kitchen: broth (after 2 s), salad (3 s), stew (4 s) and gazpacho (6 s).

The delicate part is closing `out`. Neither of the two goroutines that pour into it can close it: if the hot one finished first and closed it, the cold one would be handing over through a closed channel, and that's a panic (chapter 16). That's why there's a third goroutine, `closer`, that waits for the two of them with `wg.Wait()` and only then closes. And `merge` itself can't do the waiting: it has to return `out` right away, so that `main` can start picking up.


### 4 · Limiting: a semaphore

:::{tip} Predict
There are four pizzas, each one spends 1 second in the oven, and there are only 2 ovens. How long does the whole thing take? What do pizza 3 and pizza 4 do in the meantime?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	ovens := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			ovens <- struct{}{}
			time.Sleep(time.Second)
			<-ovens
		})
	}
	wg.Wait()
	fmt.Println("4 pizzas baked")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-4.json","config":{"etiqueta":"semaphore","idea":"Four pizzas and two ovens.","titulo":"In line for the oven","nombres":{"goroutine 1":"pizza 1","goroutine 2":"pizza 2","goroutine 3":"pizza 3","goroutine 4":"pizza 4"},"notas":{"13":"`pizza 1` leaves `{}` in the channel `ovens`, without waiting for anybody: it holds 1 of 2. `{}` is `struct{}{}`, an empty token: what counts is the slot it takes up."}}}
```

`ovens` is a channel with 2 slots that works as a **semaphore**. To go into the oven, a pizza leaves a token in the channel; on its way out, it picks one up. The first two leave their token and go in. The third one finds the channel full and has to wait, as with the full shelf of chapter 16, until a pizza comes out and frees a slot. There are never more than 2 pizzas inside, and it's all done after **2 seconds**.

The token is `struct{}{}`, which the viewer writes as `{}`: a value of type `struct{}`, a *struct* without fields, which takes up no memory. It carries nothing inside, because the only thing that matters is the slot it takes up.


### 5 · A generator you can stop

:::{tip} Predict
`dispense` gives out numbers, 1, 2, 3…, without end, like the ticket dispenser at the deli. `main` takes three and leaves. How many goroutines are left alive at the end?
:::

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func dispense(ctx context.Context) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := 1; ; n++ {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	numbers := dispense(ctx)
	for range 3 {
		n := <-numbers
		fmt.Println("number", n)
	}
	cancel()
	time.Sleep(time.Second)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-5.json","config":{"etiqueta":"generator","idea":"A channel without end, and a context to stop it.","titulo":"The ticket dispenser","nombres":{"goroutine 1":"dispense"}}}
```

`dispense` is a **generator**: a function that returns a channel and, behind it, a goroutine that keeps filling it as long as someone picks up. Since it has no end, that goroutine would never finish on its own: if `main` left without saying so, it would stay stuck at `out <- n` forever, the leak from chapter 19. That's why each handover goes inside a `select` with `ctx.Done()`: either it hands over the next number, or it finds out that it has been canceled and returns. When it returns, the `defer close(out)` closes the channel. It prints `goroutines alive: 1`: only `main` is left.

Look at step 18. `main` hasn't printed number 1 yet, and `dispense` already has the 2 ready and is waiting for someone to pick it up. A generator is always one step ahead.


### 6 · The results, in order

:::{tip} Predict
Three cooks prepare three tickets at the same time, and nobody knows which one will finish first. In what order do they end up in `ready`?
:::

```go
package main

import (
	"fmt"
	"strings"
	"sync"
)

func main() {
	tickets := []string{"bravas", "broth", "flan"}
	ready := make([]string, len(tickets))
	var wg sync.WaitGroup
	for i, c := range tickets {
		wg.Go(func() {
			ready[i] = strings.ToUpper(c)
		})
	}
	wg.Wait()
	fmt.Println(ready)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-6.json","config":{"etiqueta":"by index","idea":"Three goroutines, three boxes.","titulo":"Each ticket in its own box","nombres":{"goroutine 1":"cook 1","goroutine 2":"cook 2","goroutine 3":"cook 3"}}}
```

Each cook writes to **its own** box, `ready[i]`, and no other goroutine touches it. There's no race (chapter 18), even though all three write to the same *slice* at the same time: each one writes to a different place in memory. The order doesn't depend on who finishes first, but on the index, and the result is always `[BRAVAS BROTH FLAN]`.

Each goroutine takes along the `i` and the `c` of its own pass (chapter 15). It's the simplest way to split up a job and collect the results in order, without any channels: `wg.Wait()` guarantees that, when `main` reads `ready`, all three have already written.


### 7 · The first error stops them all

:::{tip} Predict
Two peelers take potatoes from the same sack, and peeling one takes a second. The third potato is rotten. What does `main` print? Does either of the peelers go on peeling the potatoes that are left?
:::

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func peel(ctx context.Context, potatoes <-chan string, stop context.CancelCauseFunc, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range potatoes {
		select {
		case <-time.After(time.Second):
		case <-ctx.Done():
			return
		}
		if p == "rotten" {
			stop(errors.New("there was a rotten potato"))
			return
		}
	}
}

func main() {
	ctx, stop := context.WithCancelCause(context.Background())
	potatoes := make(chan string, 6)
	for _, p := range []string{"good", "good", "rotten", "good", "good", "good"} {
		potatoes <- p
	}
	close(potatoes)
	var wg sync.WaitGroup
	wg.Add(2)
	go peel(ctx, potatoes, stop, &wg)
	go peel(ctx, potatoes, stop, &wg)
	wg.Wait()
	fmt.Println("stopped:", context.Cause(ctx))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/20-patrones-7.json","config":{"etiqueta":"first error","idea":"One rotten potato stops both peelers.","titulo":"Stop, there's a rotten one!","nombres":{"peel":"peeler 1","peel 2":"peeler 2"},"notas":{"48":"`ctx.Done()` is already closed: `peeler 2` goes into that case and returns, without peeling that potato. Before it leaves, it does what it had pending, `wg.Done()`, which takes one off `wg` in `main`: none left. Next up: `main`."}}}
```

Both peelers share the same context, `ctx`, and both have `stop`, the function that cancels it with a reason (chapter 19). While they peel, each of them looks at `ctx.Done()` in a `select`. The one that finds the rotten potato calls `stop` with the error and leaves. The other one finds out at its next `select`, drops the potato it had in its hand and leaves too. Nobody touches the ones still in the sack. `main` waits for both of them and prints the reason, which it gets from `context.Cause(ctx)`: `stopped: there was a rotten potato`.

::::{div}
:class: afondo
**`errgroup`.** This pattern is so common that it has a package of its own, `errgroup`, in `golang.org/x/sync`: a module by the Go team, but outside the standard library (modules arrive in chapter 23). `errgroup.WithContext` gives you a group and a context; each task is started with `g.Go` and returns an `error`. If one of them returns an error, the context is canceled, and `g.Wait()` waits for them all and returns the first error. Besides that, `g.SetLimit(k)` works as a semaphore: there are never more than `k` tasks running. It's exercise 8.
::::


:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Splitting up among $k$ | $k$ goroutines that pick up from the same channel | a `ThreadPoolExecutor(k)`; its `map` returns the results in order | $k$ threads and a channel; the standard library has nothing ready-made for this |
| Merging several inputs | one goroutine per input, which pours into a channel | a `queue.Queue` that several threads write to | the channel in the standard library is `mpsc`, *multiple producer, single consumer*: you clone the sender, `tx.clone()`, one per thread |
| Limiting to $k$ at a time | a channel with $k$ slots | `asyncio.Semaphore(k)` | there's no semaphore in the standard library: you count by hand |
| The first error stops them all | a context with `WithCancelCause`, or `errgroup` | `asyncio.TaskGroup` (since Python 3.11) cancels the other tasks | there's nothing ready-made: you let them know by hand |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** The most famous *pipeline* is the Unix pipe: `ls | sort | head` chains three programs, and each one passes its output to the next. Doug McIlroy proposed pipes at Bell Labs, Ken Thompson programmed them, and they first appear in the manual for Unix version 3, from February 1973. In Go, Rob Pike showed the generator and the *fan-in* in his talk “Go Concurrency Patterns”, at Google I/O in June 2012. Sameer Ajmani wrote the guide to the *pipeline*, with *fan-out*, *fan-in* and cancellation, on the Go blog on March 13, 2014 ([“Go Concurrency Patterns: Pipelines and cancellation”](https://go.dev/blog/pipelines)).
- **Math.** With $n$ equal tasks of $t$ seconds and $k$ workers, you need $\lceil n/k \rceil$ rounds, and the job takes $\lceil n/k \rceil \cdot t$. Six potatoes among 3 cooks: $\lceil 6/3 \rceil = 2$ seconds; four pizzas in 2 ovens: $\lceil 4/2 \rceil = 2$. With 7 potatoes it would be 3 seconds: the seventh one gets a round all to itself.
- **Back of the envelope.** On a line of stations, one piece takes the sum of all the stages but, once the line is running, a piece comes out as often as the **slowest stage** allows. If bringing takes 1 s, peeling 3 s and chopping 2 s, the first potato comes out after 6 s, and after that, one every 3 s: 10 potatoes take $6 + 9 \cdot 3 = 33$ seconds, compared with the $10 \cdot 6 = 60$ of doing them one by one. To go faster you have to reinforce the slow stage: put in several peelers, a *fan-out* inside the line (exercise 7).

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"In Rust, the channel in the standard library is mpsc: many senders, a single receiver. To merge several inputs, each thread takes a clone of the sender."}
]}
```

## What is still missing

In this part there have been up to six goroutines at once, and a real server has thousands. But the computer only has a few cores. Who decides which goroutine works at any given moment, and on which core? Why does a goroutine cost so little and a system thread so much? It's Go's **scheduler**, and with it begins the last part of the book, “On the inside, and like a professional”.

## Exercises

1. **Predict.** In section 2 there are 7 potatoes and 3 cooks. How long does it take? And with 6 potatoes and 4 cooks?

2. **One more stage.** Add a stage to the line in section 1, `wash`, between `bring` and `peel`. It should print `potato washed peeled and chopped` and `carrot washed peeled and chopped`.

3. **Predict.** In section 4, `ovens` now has 1 slot. How long does it take? And with 4 slots?

4. **Who closes?** In section 3, someone takes out the goroutine `closer` and writes `wg.Wait()` and `close(out)` directly in `merge`, right before `return out`. What happens?

5. **Without saying so.** In section 5, `main` doesn't call `cancel()`: the line is changed to `_ = cancel`. What does it print at the end?

6. **Counting in order.** Write `func count(texts []string) []int`, which counts the letters in each text with one goroutine per text and returns the results in the same order. `count([]string{"café", "pie", "té"})` should give `[4 3 2]`.

::::{div}
:class: afondo
7. **Two peelers on the line.** In section 1, peel with two goroutines that pick up from the same channel and merge their outputs with `merge`, the one from section 3, before `chop`. Do the vegetables still come out in the same order?

8. **With `errgroup`.** Rewrite section 7 with `golang.org/x/sync/errgroup`. You need a module: `go mod init kitchen` and `go get golang.org/x/sync`.
::::

## Answers

1. 3 seconds: $\lceil 7/3 \rceil = 3$ rounds, and in the third round only one cook peels. With 4 cooks, 2 seconds: $\lceil 6/4 \rceil = 2$, and in the second round two cooks have nothing to do.

2. `wash` is like `peel`, but it adds a different word:

   ```text
   func wash(in <-chan string) <-chan string {
       out := make(chan string)
       go func() {
           for v := range in {
               washed := v + " washed"
               out <- washed
           }
           close(out)
       }()
       return out
   }
   ```

   And in `main`: `for v := range chop(peel(wash(bring("potato", "carrot"))))`.

3. With 1 slot, 4 seconds: the pizzas go in one by one. With 4 slots, 1 second: they all go in at once, and the semaphore doesn't limit anything.

4. It gets stuck: `fatal error: all goroutines are asleep - deadlock!`. `merge` waits for the goroutines that pour, and those wait for someone to pick up from `out`; but `main` can't pick up, because it's still inside `merge`, waiting. That's why the waiting and the closing go in a goroutine of their own.

5. `number 1`, `number 2`, `number 3` and `goroutines alive: 2`. `dispense` stays in the `select` forever, holding the 4, waiting for someone to pick it up: a leak.

6. For example, with `unicode/utf8` (chapter 7):

   ```text
   func count(texts []string) []int {
       n := make([]int, len(texts))
       var wg sync.WaitGroup
       for i, t := range texts {
           wg.Go(func() {
               n[i] = utf8.RuneCountInString(t)
           })
       }
       wg.Wait()
       return n
   }
   ```

   With `len(t)` you'd get `[5 3 3]`: each `é` takes up two bytes.

7. For example:

   ```text
   vegetables := bring("potato", "carrot")
   for v := range chop(merge(peel(vegetables), peel(vegetables))) {
       fmt.Println(v)
   }
   ```

   Each `peel` starts its own goroutine, and both of them pick up from the same channel. Both vegetables come out, but the order is no longer guaranteed: it depends on which of the two peelers finishes first. With several workers on a stage, the line gains speed and loses the order.

8. For example:

   ```text
   g, ctx := errgroup.WithContext(context.Background())
   for range 2 {
       g.Go(func() error {
           for p := range potatoes {
               select {
               case <-time.After(time.Second):
               case <-ctx.Done():
                   return nil
               }
               if p == "rotten" {
                   return errors.New("there was a rotten potato")
               }
           }
           return nil
       })
   }
   fmt.Println("stopped:", g.Wait())
   ```

   It prints `stopped: there was a rotten potato`. You no longer need `wg`, or to pass `stop` to each goroutine: the group waits, cancels and keeps the first error.
