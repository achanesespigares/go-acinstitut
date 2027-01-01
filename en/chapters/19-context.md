---
title: When it gets stuck
subtitle: Deadlocks and context
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

Table 4 has ordered a broth. Two minutes later, they get up and leave. If nobody tells the kitchen, the cook keeps working on the broth, brings it to the window… and stays there, plate in hand, waiting for a waiter who isn't going to come. Meanwhile, he doesn't cook anything else.

In a well-run restaurant, the waiter calls out “**cancel four!**” and the kitchen drops it. And some tickets come with their own deadline: “if the rice isn't ready in twenty minutes, it's canceled”.

## The question

In chapter 17, a `select` with `time.After` stopped waiting for a goroutine, but the goroutine was still there, stuck forever: a **leak**. And in chapter 18, two goroutines were waiting for each other. How do you tell a goroutine to drop what it's doing? What about ten of them at once? And how do you put a deadline on a whole job?

## The idea

Go has a package for that, `context`. A **context** is a signal that you pass to all the goroutines of a job. As long as it's alive, they work; when it's **canceled**, its `Done()` channel is closed, and all the goroutines watching it find out at once (when a channel is closed, everybody sees it: chapter 17).

| You write | What it means |
|---|---|
| `ctx, cancel := context.WithCancel(parent)` | a new context, and the function that cancels it |
| `ctx, cancel := context.WithTimeout(parent, 3*time.Second)` | the same, and it also cancels itself after 3 seconds |
| `defer cancel()` | cancel it at the end, whatever happens |
| `case <-ctx.Done():` | in a `select`: if it's canceled, go this way |
| `ctx.Err()` | `nil` as long as it's alive; if not, why it was canceled |
| `context.Background()` | the background context, which is never canceled: the root of them all |

## Building it

### 1 · The leak

:::{tip} Predict
It's the program from chapter 17, but `main` doesn't finish right away: it waits 4 more seconds and counts the goroutines that are alive with `runtime.NumGoroutine()`. How many are there?
:::

```go
package main

import (
	"fmt"
	"runtime"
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
	time.Sleep(4 * time.Second)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-1.json","config":{"etiqueta":"leak","idea":"main stops waiting for the broth. What about cook?","titulo":"The broth that nobody picks up"}}
```

It prints `goroutines alive: 2`: `main` and `cook`. At second 5, `cook` has the broth and wants to hand it over, but nobody picks up from `hot` anymore. It's left waiting forever.

Go doesn't say anything. It only detects a deadlock when **all** the goroutines are waiting (chapters 15 and 18). Here `main` is still working, so `cook` stays stuck in silence. In a server that leaves a goroutine like that behind on every request, leaks pile up: each goroutine starts with 2 KB of stack (chapter 5), and a million requests are 2 GB of memory that you never get back.

### 2 · Canceling: `context.WithCancel`

:::{tip} Predict
`cook` receives `ctx` and waits for two things: for 5 seconds to go by or for `ctx` to be canceled. After 2 seconds, `main` calls `cancel()`. What does `cook` print?
:::

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func cook(ctx context.Context, dish string, done chan string) {
	select {
	case <-time.After(5 * time.Second):
		done <- dish
	case <-ctx.Done():
		fmt.Println("kitchen: stops making the", dish, "-", ctx.Err())
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan string)
	go cook(ctx, "broth", done)
	time.Sleep(2 * time.Second)
	fmt.Println("table 4 leaves")
	cancel()
	time.Sleep(time.Second)
	fmt.Println("end of service")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-2.json","config":{"etiqueta":"WithCancel","idea":"main cancels the context. How does cook find out?","titulo":"Cancel four!"}}
```

It prints `table 4 leaves`, `kitchen: stops making the broth - context canceled` and `end of service`. `cancel()` cancels `ctx`, `ctx.Done()` is closed, and the `select` in `cook` goes into that case.

Notice that `main` doesn't touch `cook`: it can't stop it from outside. It only **lets it know**, and it's `cook` that looks at the signal and decides to leave. In Go, you don't kill a goroutine: you ask it to finish.

`context.WithCancel` receives a parent context (here, `context.Background()`, the background one) and returns two things: the new context and the function that cancels it. By custom, the context is called `ctx` and goes **first** among the parameters of the function.

### 3 · With a deadline: `context.WithTimeout`

:::{tip} Predict
The broth takes 5 seconds and the context has a timeout of 3. This time `cook` looks at `ctx` too. How many goroutines are left alive at the end?
:::

```go
package main

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

func cook(ctx context.Context, dish string, seconds int, done chan string) {
	select {
	case <-time.After(time.Duration(seconds) * time.Second):
		done <- dish
	case <-ctx.Done():
		return
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan string)
	go cook(ctx, "broth", 5, done)
	select {
	case p := <-done:
		fmt.Println("serving", p)
	case <-ctx.Done():
		fmt.Println("canceled:", ctx.Err())
	}
	time.Sleep(time.Second)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-3.json","config":{"etiqueta":"WithTimeout","idea":"Time runs out. Who finds out?","titulo":"If it isn't there in three minutes"}}
```

It prints `canceled: context deadline exceeded` and `goroutines alive: 1`. After 3 seconds, `ctx` cancels itself. **Both** goroutines find out: `main`, which stops waiting for the broth, and `cook`, which drops the broth and leaves. That's the end of the leak from section 1.

`ctx.Err()` says why it was canceled: `context canceled` if someone called `cancel`, and `context deadline exceeded` if the time ran out.

Even though the timeout cancels the context by itself, you still have to call `cancel`: that's what the `defer cancel()` right after it is for. If the job is done before the deadline, `cancel` frees the timer that the context carries inside. If you forget it, `go vet` warns you (exercise 4).

### 4 · One signal for all of them

:::{tip} Predict
Three cooks with the same `ctx`, which runs out after 3 seconds: a broth that takes 1, a stew that takes 4 and bread that takes 2. What does each one print?
:::

```go
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func cook(ctx context.Context, dish string, seconds int, wg *sync.WaitGroup) {
	defer wg.Done()
	select {
	case <-time.After(time.Duration(seconds) * time.Second):
		fmt.Println("ready:", dish)
	case <-ctx.Done():
		fmt.Println("canceled:", dish)
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(3)
	go cook(ctx, "broth", 1, &wg)
	go cook(ctx, "stew", 4, &wg)
	go cook(ctx, "bread", 2, &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-4.json","config":{"etiqueta":"all at once","idea":"A single context for three goroutines.","titulo":"The whole ticket"}}
```

It prints `ready: broth`, `ready: bread` and `canceled: stew`. All three look at the same `ctx`; the two quick ones finish before the deadline, and the stew finds out after 3 seconds that it has been canceled.

It doesn't matter whether there are three goroutines or a thousand: a single `cancel` (or a single deadline) lets them all know, because the closing of a channel is seen by everyone waiting on it. That's what you couldn't do by handing over values through a channel, one value for each goroutine.

### 5 · An endless job, with an end to the shift

:::{tip} Predict
`waiter` sees to orders in a `for` without a condition. `main` passes it two and calls `cancel()`. Does it finish?
:::

```go
package main

import (
	"context"
	"fmt"
	"time"
)

func waiter(ctx context.Context, orders chan string) {
	for {
		select {
		case p := <-orders:
			fmt.Println("brings", p)
		case <-ctx.Done():
			fmt.Println("waiter: my shift is over")
			return
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	orders := make(chan string)
	go waiter(ctx, orders)
	orders <- "bravas"
	orders <- "croquetas"
	cancel()
	time.Sleep(time.Second)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-5.json","config":{"etiqueta":"for + ctx.Done()","idea":"A loop that serves orders until the shift is over.","titulo":"The waiter's shift","nombres":{"waiter":"waiter"}}}
```

It prints `brings bravas`, `brings croquetas` and `waiter: my shift is over`. It's the loop from section 4 of chapter 17, with `ctx.Done()` instead of a handmade `closing` channel. This is what almost all goroutines that run forever look like, such as the ones in a server: a `for` with a `select`, and in the `select`, always, a case for `ctx.Done()`.

::::{div}
:class: afondo
### 6 · The tree of contexts

:::{tip} Predict
`service` is the context for the evening service; `table4` and `table7` are its children. First table 4 leaves (`leave()`), and then the service closes (`closeUp()`). What does each `Println` print?
:::

```go
package main

import (
	"context"
	"fmt"
)

func main() {
	service, closeUp := context.WithCancel(context.Background())
	table4, leave := context.WithCancel(service)
	table7, leave7 := context.WithCancel(service)
	defer leave7()
	leave()
	fmt.Println(service.Err(), table4.Err(), table7.Err())
	closeUp()
	fmt.Println(service.Err(), table4.Err(), table7.Err())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-6.json","config":{"etiqueta":"parents and children","idea":"Canceling a child, and then the parent.","titulo":"The service and its tables"}}
```

It prints `<nil> context canceled <nil>` and then `context canceled context canceled context canceled`. Canceling a child doesn't touch the parent or the siblings. Canceling the parent cancels all of its children, and the children of its children.

Contexts form a **tree**: each one has a parent, and the root is `context.Background()`. A big job (a request to a server) has its own context, and each part of it (a query to the database, a call to another service) uses a child, maybe with a shorter deadline. If the request is canceled, everything that hangs from it is canceled.

A child can't outlive its parent: if the parent runs out after 2 seconds, a child with a timeout of 5 is canceled after 2 as well (exercise 7). The `context` documentation says so: if the parent's deadline is already earlier, the child's doesn't count.

### 7 · With a reason: `WithCancelCause`

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

var ErrLeft = errors.New("the customer has left")

func main() {
	ctx, cancel := context.WithCancelCause(context.Background())
	cancel(ErrLeft)
	fmt.Println(ctx.Err())
	fmt.Println(context.Cause(ctx))
	fmt.Println(errors.Is(context.Cause(ctx), ErrLeft))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/19-context-7.json","config":{"etiqueta":"Cause","idea":"Canceling, and saying why.","titulo":"The customer has left"}}
```

`ctx.Err()` can only say `context canceled` or `context deadline exceeded`. With `context.WithCancelCause`, the function that cancels receives an error with the reason, and `context.Cause(ctx)` returns it: `the customer has left`. Since it's a real error, `errors.Is` recognizes it (chapter 12).
::::

**Three `context` customs**, which come from the package's documentation:

- `ctx` goes first among the parameters, and it isn't stored inside a `struct`: it's passed to each function that needs it.
- Every `WithCancel` or `WithTimeout` has its `cancel`, and it always gets called, normally with `defer cancel()`. `go vet` checks it.
- A context can also carry values (`context.WithValue`), but only data about the request that travels along with it, such as who made it; don't use one to pass parameters behind the scenes.

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Asking it to stop | `context.WithCancel`, and the goroutine looks at `ctx.Done()` | with threads, a `threading.Event` that the thread looks at; with `asyncio`, `task.cancel()`, which raises `CancelledError` inside the task | there's nothing in the standard library: you let it know by hand, with an `AtomicBool` or by closing a channel |
| A deadline for a whole job | `context.WithTimeout` | `async with asyncio.timeout(3):`, which raises `TimeoutError` | you use a separate library, such as `tokio` |
| Stopping it from outside, by force | it can't be done | it can't be done, with threads | it can't be done |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In all three, you don't kill a thread or a goroutine from outside: you let it know, and it finishes by itself.
:::

## Connections

- **History.** In Google's servers, each request is handled in its own goroutine, and that one starts others for the database and other services. To let them all know at once, Google made the `context` package; Sameer Ajmani presented it on the Go blog on July 29, 2014 ([“Go Concurrency Patterns: Context”](https://go.dev/blog/context)). Since [Go 1.7](https://go.dev/doc/go1.7#context), in 2016, it's in the standard library.
- **Math.** Each context has a single parent, and all of them hang from `context.Background()`: it's a **tree** with a root. Canceling a context cancels its **subtree**, itself and all the ones that hang from it, and nothing else. A tree with $n$ nodes has $n - 1$ edges, one for each child: each `WithCancel` adds a node and an edge.
- **Back of the envelope.** A goroutine that is stuck starts with 2 KB of stack. One leak per request, at 1000 requests per second, comes to $1000 \cdot 3600 = 3.6$ million goroutines in an hour: more than 7 GB.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"In Rust, join waits for a thread, and a channel comes to an end when there's nobody left on the other side. Letting a thread know that it should stop is done by hand."}
]}
```

## What is still missing

Now all the pieces are here: goroutines, channels, `select`, locks and contexts. But so far each program puts them together in its own way. Are there ways of putting them together that keep coming up, like the basic recipes of a kitchen? A line of stations, where each one does one thing and passes the dish to the next; or ten cooks sharing a mountain of potatoes. These are the **patterns** of concurrency, and among them is the *pipeline* that chapter 16 promised.

## Exercises

1. **Predict.** In section 4, the timeout is now 5 seconds. What does it print?

2. **Fix the leak.** Rewrite section 1 with a context that has a timeout of 3 seconds, so that `cook` doesn't get stuck either waiting for the broth or handing it over. At the end it should print `goroutines alive: 1`.

3. **Predict.** What does it print?

   ```text
   ctx, cancel := context.WithCancel(context.Background())
   fmt.Println(ctx.Err())
   cancel()
   cancel()
   fmt.Println(ctx.Err())
   ```

4. **Without `cancel`.** What does `go vet` say about this program?

   ```text
   ctx, _ := context.WithTimeout(context.Background(), time.Second)
   fmt.Println(ctx.Err())
   ```

5. **Counting until the deadline.** A goroutine hands over a dish every second and never stops. Write a `main` that counts the dishes that arrive until a context with a timeout of 3.5 seconds runs out.

6. **Predict.** `service` is canceled by hand after 3 seconds; `table4` is its child, with a timeout of 1 second. After 2 seconds, what does `fmt.Println(service.Err(), table4.Err())` print?

::::{div}
:class: afondo
7. **The child's deadline.** The parent has a timeout of 2 seconds, and its child has one of 5. When is the child canceled, and what does its `Err()` say?

8. **Clearing the table.** `context.AfterFunc(ctx, f)` runs `f`, in its own goroutine, when `ctx` is canceled. Write a program that prints `table 4 asks for the bill` and cancels the context, so that the line `clear table 4` then appears all by itself.
::::

## Answers

1. `ready: broth`, `ready: bread` and `ready: stew`: the stew is done at second 4, before the deadline.

2. `cook` looks at `ctx` while it cooks and also while it hands over:

   ```text
   func cook(ctx context.Context, dish string, seconds int, window chan string) {
       select {
       case <-time.After(time.Duration(seconds) * time.Second):
       case <-ctx.Done():
           return
       }
       select {
       case window <- dish:
       case <-ctx.Done():
       }
   }

   func main() {
       ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
       defer cancel()
       hot := make(chan string)
       go cook(ctx, "broth", 5, hot)
       select {
       case p := <-hot:
           fmt.Println("serving", p)
       case <-ctx.Done():
           fmt.Println("the broth is taking too long: I'll serve bread")
       }
       time.Sleep(4 * time.Second)
       fmt.Println("goroutines alive:", runtime.NumGoroutine())
   }
   ```

   The first `select` is enough for this case, but the second one protects the handover: if the broth came out just when `main` gives up, `cook` wouldn't be left holding it.

3. `<nil>` and `context canceled`. Calling `cancel` twice is no problem: after the first one, the rest do nothing (closing a channel twice, on the other hand, is a panic: chapter 16).

4. `the cancel function returned by context.WithTimeout should be called, not discarded, to avoid a context leak`.

5. For example:

   ```text
   ctx, cancel := context.WithTimeout(context.Background(), 3500*time.Millisecond)
   defer cancel()
   n := 0
   for {
       select {
       case <-dishes:
           n++
       case <-ctx.Done():
           fmt.Println(n)
           return
       }
   }
   ```

   It prints `3`.

6. `<nil> context deadline exceeded`. The child runs out at its own deadline, after 1 second, and that doesn't touch the parent.

7. After 2 seconds, with `context deadline exceeded`: it's canceled along with its parent, even though its own timeout is longer.

8. For example:

   ```text
   ctx, cancel := context.WithCancel(context.Background())
   context.AfterFunc(ctx, func() {
       fmt.Println("clear table 4")
   })
   fmt.Println("table 4 asks for the bill")
   cancel()
   time.Sleep(time.Second)
   ```

   The `time.Sleep` gives the goroutine from `AfterFunc` time to print before `main` finishes.
