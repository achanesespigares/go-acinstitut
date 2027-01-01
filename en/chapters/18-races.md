---
title: Sharing without colliding
subtitle: Races and Mutex
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

On the chalkboard behind the bar it says: **croquetas, 1 left**. Ana looks at it, sees the 1 and goes to the table to take the order. Meanwhile Luis comes along, looks at the board, sees the 1 (Ana hasn't erased it yet) and goes off to take an order too. Both tables order croquetas. When each of them comes back, they take one off the number on the board.

They've sold two servings, and there was only one. The board says **−1**.

On their own, neither of them has done anything wrong. The problem is in the gap between *looking* and *writing it down*: for that little while, the board belonged to both of them.

## The question

Until now, goroutines passed things to each other through channels, and each dish had a single owner at a time. What happens when several goroutines read and write **the same variable**? And how do you fix it?

## The idea

That's what a **data race** is: two goroutines use the same variable, at least one of them writes to it, and nothing says which one goes first. The result depends on who gets there first.

The classic solution is a **lock**, which in Go is called `sync.Mutex` (short for *mutual exclusion*). Whoever locks it has it; anyone who wants to lock it and finds it already locked has to wait.

| You write | What it means |
|---|---|
| `var mu sync.Mutex` | a lock, open |
| `mu.Lock()` | lock it; if it's already locked, wait for someone to unlock it |
| `mu.Unlock()` | unlock it |
| `defer mu.Unlock()` | unlock it on the way out of the function, whatever happens |
| `var n atomic.Int64` | a number that is read and changed in a single step |
| `go run -race` | runs the program looking for data races |

## Building it

### 1 · One serving, two waiters

:::{tip} Predict
Ana arrives at second 0 and Luis at second 1. Each of them looks to see if there are any left, takes 2 seconds to take the order and takes one off. What does the program print?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	left := 1
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		if left > 0 {
			time.Sleep(2 * time.Second)
			left--
			fmt.Println(waiter, "sells croquetas")
		}
	}
	wg.Add(2)
	go sell("Ana", 0)
	go sell("Luis", 1)
	wg.Wait()
	fmt.Println("left:", left)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-1.json","config":{"etiqueta":"race","idea":"Ana and Luis look at the same variable. Which of them changes it first?","titulo":"The chalkboard behind the bar","nombres":{"sell":"Ana","sell 2":"Luis"},"notas":{"14":"`left > 0` is true: it goes in. But `Ana` is already selling that serving: she has seen it, and she hasn't taken it off yet. `Luis` looks at `left`, sees a 1, and believes it."}}}
```

It prints `left: -1`. Look at the step where Luis looks at `left`: it's 1, because Ana is still taking the order. Both of them go into the `if`, and both of them take one off.

`sell` is a function without a name that takes `left` along: the variable itself, not a copy (chapter 13). That's why both goroutines touch the same one.

The viewer runs the goroutines one at a time, and the bug always shows up here because Ana lets 2 seconds go by between looking and taking one off. In a real program that gap is a matter of nanoseconds, and the bug shows up *sometimes*: one time in a thousand, or only under heavy load, or only on the server. That's why races are so hard to find.

Go comes with a detector for this. With `go run -race`, the program runs with every read and every write being watched:

```text
==================
WARNING: DATA RACE
Write at 0x00c000018178 by goroutine 8:
  main.main.func1()
      program.go:17 +0x111

Previous read at 0x00c000018178 by goroutine 9:
  main.main.func1()
      program.go:15 +0xd1
...
Found 1 data race(s)
exit status 66
```

One goroutine (Ana) writes on line 17 to the variable that another one (Luis) had read on line 15, and nothing puts those two things in order. The detector doesn't need the bug to show up: it only has to see that it *could* happen.

### 2 · With a lock

:::{tip} Predict
Now `sell` locks `mu` before looking and unlocks it at the end. Luis arrives while Ana still has the lock. What does it print?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	left := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		mu.Lock()
		if left > 0 {
			time.Sleep(2 * time.Second)
			left--
			fmt.Println(waiter, "sells croquetas")
		} else {
			fmt.Println(waiter, "can't: none left")
		}
		mu.Unlock()
	}
	wg.Add(2)
	go sell("Ana", 0)
	go sell("Luis", 1)
	wg.Wait()
	fmt.Println("left:", left)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-2.json","config":{"etiqueta":"sync.Mutex","idea":"Luis arrives while Ana has the lock. What does he do?","titulo":"A lock on the board","nombres":{"sell":"Ana","sell 2":"Luis"}}}
```

It prints `Ana sells croquetas`, `Luis can't: none left` and `left: 0`. Luis arrives at second 1, wants to lock `mu`, and finds it locked: he has to wait. At second 2, Ana takes one off, prints and unlocks. Then Luis locks it, looks, and there's nothing left.

What is between `Lock` and `Unlock` is called a **critical section**: only one goroutine can be inside at a time. Looking and taking one off have become a single thing, which nobody can split down the middle.

### 3 · Forgetting to unlock

:::{tip} Predict
Now there are three of them: Ana, Luis and Marta. If `left` is 0, `sell` prints a message and leaves with `return`. What happens to Marta?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	left := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		mu.Lock()
		if left == 0 {
			fmt.Println(waiter, "can't: none left")
			return
		}
		left--
		fmt.Println(waiter, "sells croquetas")
		mu.Unlock()
	}
	wg.Add(3)
	go sell("Ana", 0)
	go sell("Luis", 1)
	go sell("Marta", 2)
	wg.Wait()
	fmt.Println("left:", left)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-3.json","config":{"etiqueta":"deadlock","idea":"Luis leaves through the return. Who unlocks the lock?","titulo":"The lock that nobody opens","nombres":{"sell":"Ana","sell 2":"Luis","sell 3":"Marta"}}}
```

Ana sells and unlocks. Luis finds 0 and leaves through the `return`… without ever getting to `mu.Unlock()`. The lock stays locked, and its owner is gone. Marta waits forever, `main` waits for Marta, and Go stops the program:

```text
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [sync.WaitGroup.Wait]:
...
goroutine 9 [sync.Mutex.Lock]:
```

The fix is the same as with the `defer`s of chapter 5: unlock the lock **right after** locking it, with `defer`, so that it gets unlocked no matter which way the function leaves (exercise 2):

```text
mu.Lock()
defer mu.Unlock()
```

### 4 · The notebook: a map with its lock

Chapter 8 left a promise pending: a map written to by several goroutines at the same time can crash the program (`fatal error: concurrent map writes`). The custom in Go is to keep the map **next to its lock**, in a `struct`, and to touch it only with methods that lock first.

```go
package main

import (
	"fmt"
	"sync"
)

type Notebook struct {
	mu     sync.Mutex
	orders map[string]int
}

func (l *Notebook) WriteDown(dish string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.orders[dish]++
}

func main() {
	notebook := &Notebook{orders: map[string]int{}}
	var wg sync.WaitGroup
	for _, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() {
			notebook.WriteDown(p)
		})
	}
	wg.Wait()
	fmt.Println(notebook.orders["bravas"], notebook.orders["croquetas"])
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-4.json","config":{"etiqueta":"defer Unlock","idea":"Three waiters write in the same notebook. Each one locks before writing.","titulo":"The order notebook","nombres":{"goroutine 1":"waiter 1","goroutine 2":"waiter 2","goroutine 3":"waiter 3"}}}
```

It prints `2 1`. Each call to `WriteDown` locks `l.mu`, writes, and unlocks it on the way out, because of the `defer`. Whoever has the notebook in hand can write; the rest wait their turn.

`wg.Go` (chapter 15) doesn't say what each goroutine is called; the viewer calls them `waiter 1`, `waiter 2` and `waiter 3`.

Two important things about this way of working:

- **The lock protects the data, not the code.** It works because *everybody* who touches `orders` goes through `l.mu`. If a method reads `orders` without locking, there's a race again, even if all it does is read (exercise 3).
- **You don't copy the lock.** `Notebook` is always used through a pointer (`*Notebook`): a copy would carry its own lock, which protects nothing. `go vet` warns you (`passes lock by value`), as with the `WaitGroup` in chapter 15.

### 5 · Counting without a lock: `atomic`

For something as small as adding one, a lock is a lot. The `sync/atomic` package has numbers that the processor changes **in a single step**: nobody can read them halfway through.

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var served atomic.Int64
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			served.Add(1)
		})
	}
	wg.Wait()
	fmt.Println("served:", served.Load())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-5.json","config":{"etiqueta":"atomic.Int64","idea":"Three waiters add one to the same number, without a lock.","titulo":"Dishes served","nombres":{"goroutine 1":"waiter 1","goroutine 2":"waiter 2","goroutine 3":"waiter 3"}}}
```

It prints `served: 3`, and with 1000 goroutines it would always print `served: 1000` (exercise 4 does the same count with a lock). `served.Add(1)` reads, adds and writes in a single processor instruction; `served.Load()` reads it. You never write to `served` with `=` or `++`: only with its methods.

`atomic` is good for a number on its own. If two things have to change together (taking off a serving *and* writing down who sells it), you need a lock.

::::{div}
:class: afondo
### 6 · Two crossed locks

:::{tip} Predict
To cut the bread you need the knife and the board. Ana takes the knife first; Luis takes the board first. What happens?
:::

```go
package main

import (
	"fmt"
	"sync"
	"time"
)

func prepare(cook string, first, second *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	first.Lock()
	time.Sleep(time.Second)
	second.Lock()
	fmt.Println(cook, "cuts the bread")
	second.Unlock()
	first.Unlock()
}

func main() {
	var knife, board sync.Mutex
	var wg sync.WaitGroup
	wg.Add(2)
	go prepare("Ana", &knife, &board, &wg)
	go prepare("Luis", &board, &knife, &wg)
	wg.Wait()
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-6.json","config":{"etiqueta":"crossed","idea":"Each of them has one thing and waits for the one the other has.","titulo":"The knife and the board","nombres":{"prepare":"Ana","prepare 2":"Luis"}}}
```

Ana locks `knife` and Luis locks `board`. A second later, Ana wants the board, which Luis has, and Luis wants the knife, which Ana has. Neither of them lets go of theirs: **deadlock**, and Go stops the program.

Here `first` and `second` are pointers (`*sync.Mutex`): the lock is passed by its address, never copied. For Ana, `first` is `knife`; for Luis, it's `board`.

The fix is a simple rule: **everybody locks the locks in the same order** (exercise 7). If they all take the knife first, whoever doesn't get it waits empty-handed. Chapter 19 comes back to deadlocks.

### 7 · Looking and changing in a single step: `CompareAndSwap`

:::{tip} Predict
Program 1 again, but `left` is an `atomic.Int64` and the sale is made with `left.CompareAndSwap(1, 0)`. What does it print?
:::

```go
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var left atomic.Int64
	left.Store(1)
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		if left.CompareAndSwap(1, 0) {
			fmt.Println(waiter, "sells croquetas")
		} else {
			fmt.Println(waiter, "can't: none left")
		}
	}
	wg.Add(2)
	go sell("Ana", 0)
	go sell("Luis", 1)
	wg.Wait()
	fmt.Println("left:", left.Load())
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/18-carreras-7.json","config":{"etiqueta":"CompareAndSwap","idea":"Looking to see if there's one left and taking it, in a single step.","titulo":"The last serving, without a lock","nombres":{"sell":"Ana","sell 2":"Luis"},"notas":{"11":"`left.CompareAndSwap(1, 0)` looks and changes in a single step: if `left` is 1, it sets it to 0 and returns `true`. It was 1: `Ana` gets the serving, and goes in.","16":"`Luis` tries the same thing, but `left` is already 0: nothing changes, and `CompareAndSwap` returns `false`. He skips it."}}}
```

It prints `Ana sells croquetas`, `Luis can't: none left` and `left: 0`. `CompareAndSwap(old, new)` does what its name says: it only puts in `new` if what is there is `old`, and it tells you whether it did. Looking and writing down are no longer two steps with a gap in between.

Internally, locks are built from this piece. Exercise 8 uses it in a loop to sell servings as long as there are any left.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| A lock | `var mu sync.Mutex`, with `mu.Lock()` and `defer mu.Unlock()` | `lock = threading.Lock()`, and `with lock:` | `Mutex::new(data)`: the lock wraps the data, and `lock()` gives access until the end of the block |
| A data race | it compiles; `go run -race` finds it | it happens too: program 1, with threads, prints `left: -1` | it doesn't compile: `error[E0499]: cannot borrow \`left\` as mutable more than once at a time` |
| A number that changes in a single step | `atomic.Int64` | there isn't one in the standard library: you use a `Lock` | `AtomicI64`, in `std::sync::atomic` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. Rust won't let a data race compile, but it will let through a program that unlocks between looking and taking one off: that's no longer a data race, but a mistake in the logic, and no compiler sees it.
:::

## Connections

- **History.** In 1965, Edsger Dijkstra published in *Communications of the ACM*, on a single page, the problem of **mutual exclusion**: several processes, each with its critical section, and never two of them inside at once. Leslie Lamport describes it as [the beginning of the study of concurrent algorithms](https://lamport.azurewebsites.net/pubs/dijkstra.pdf). `sync.Mutex` is the solution to that problem, made into a part you can use.
- **A real case.** On August 14, 2003, a blackout left some 50 million people in the dark in the northeastern United States and Ontario. One of the causes: the alarm system in the control room of FirstEnergy, in Ohio, went silent for more than an hour, and the operators didn't know that the grid was coming down. Some eight weeks later, the bug turned up in the code: [a race condition](https://www.theregister.com/2004/04/08/blackout_bug_report/) in General Electric's XA/21 system.
- **The detector.** `-race` arrived with Go 1.1, in 2013, based on ThreadSanitizer, Google's tool for C++ ([Go blog](https://go.dev/blog/race-detector)). It uses up a lot more memory and processor time, so it's for the tests, not for the everyday program.
- **Math.** If each waiter takes two steps, looking and taking one off, there are $\binom{4}{2} = 6$ ways to interleave the four steps without putting either waiter's own out of order. Only 2 are right: the ones that do all of one and then all of the other. The other 4 sell twice. The lock leaves only the 2 right ones. With more steps and more goroutines, the interleavings grow very quickly ($\binom{2n}{n}$ with two goroutines of $n$ steps), and that's why trying it out “to see if it fails” isn't enough.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"A Mutex that wraps the data, Arc to share it, and atomics: in Rust, a data race doesn't compile."}
]}
```

## What is still missing

In section 6, Ana and Luis are left waiting for each other forever, and Go stops the program because *all* the goroutines are waiting. But if there were a single goroutine still working (a server answering requests), Go wouldn't say a word: the two of them would wait in silence, forever. It's the leak from chapter 17. How do you tell a goroutine “drop it, it's no longer needed”? And how do you put a time limit on a whole job, not on a single wait?

## Exercises

1. **Predict.** In section 1, Luis arrives at second 3 instead of second 1. What does the program print? Is there still a data race?

2. **The `defer`.** Fix section 3 without taking out the `return`: Ana should sell, and Luis and Marta should print `can't: none left`.

3. **Reading too.** Add a method `HowMany(dish string) int` to `Notebook`. Does it need the lock, if it only reads?

4. **A counter with a lock.** Write a `Counter` with a field `n int`, its lock and a method `AddOne()`. Start 1000 goroutines that add once each, and print `n`.

5. **Predict.** What does it print, and what happens after that?

   ```text
   var mu sync.Mutex
   mu.Lock()
   fmt.Println("locked once")
   mu.Lock()
   fmt.Println("locked twice")
   ```

6. **Predict.** What about this one?

   ```text
   var mu sync.Mutex
   fmt.Println("unlocking")
   mu.Unlock()
   ```

::::{div}
:class: afondo
7. **The same order.** Fix section 6 by changing a single line of `main`.

8. **Selling while there are any left.** Write `reserve(left *atomic.Int64) bool`, which takes off one serving if there are any left and returns whether it managed to, using `Load` and `CompareAndSwap` in a loop. With 3 servings and 5 goroutines calling `reserve`, how many are sold?
::::

## Answers

1. `Ana sells croquetas` and `left: 0`: by the time Luis looks, Ana has already taken one off. The result is right, but the data race is still there: nothing but the clock puts what Ana and Luis do in order. `go run -race` still sees it.

2. Lock and, on the next line, `defer mu.Unlock()`, and take out the `mu.Unlock()` at the end:

   ```text
   mu.Lock()
   defer mu.Unlock()
   if left == 0 {
       fmt.Println(waiter, "can't: none left")
       return
   }
   left--
   fmt.Println(waiter, "sells croquetas")
   ```

3. Yes. While one goroutine reads the map, another one may be writing to it: that's a data race too.

   ```text
   func (l *Notebook) HowMany(dish string) int {
       l.mu.Lock()
       defer l.mu.Unlock()
       return l.orders[dish]
   }
   ```

   With the notebook from section 4, `HowMany("bravas")` gives 2, and `HowMany("octopus")` gives 0.

4. For example:

   ```text
   type Counter struct {
       mu sync.Mutex
       n  int
   }

   func (c *Counter) AddOne() {
       c.mu.Lock()
       defer c.mu.Unlock()
       c.n++
   }
   ```

   It prints `1000`, always. Without the lock, `c.n++` means reading, adding and writing: it's the same gap as on the chalkboard, and now and then you'd get less than 1000.

5. `locked once`, and then a deadlock: `goroutine 1 [sync.Mutex.Lock]`. Go's lock doesn't know who locked it: the very goroutine that has it is left waiting for it to be unlocked.

6. `unlocking`, and `fatal error: sync: unlock of unlocked mutex`. It isn't a panic: it can't be caught with `recover`, and the program stops.

7. Have Luis take the knife first too: `go prepare("Luis", &knife, &board, &wg)`. One of them takes the knife and the other waits without holding anything; both of them end up cutting the bread.

8. For example:

   ```text
   func reserve(left *atomic.Int64) bool {
       for {
           q := left.Load()
           if q == 0 {
               return false
           }
           if left.CompareAndSwap(q, q-1) {
               return true
           }
       }
   }
   ```

   3 are sold, and `left` ends up at 0. If another goroutine changes `left` between the `Load` and the `CompareAndSwap`, the `CompareAndSwap` fails and the loop looks again.
