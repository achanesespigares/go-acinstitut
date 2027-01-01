---
title: 'Performance: measuring'
subtitle: The kitchen stopwatch
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

The new cook says that, with his knife, he chops onions faster. The head chef doesn't time him with **one** onion: a single one comes out different every time (it's bigger, it slips, the phone rings). She gives him a whole sack, starts the stopwatch **when the first onion is already on the board** (going to the pantry for the sack doesn't count), stops it with the last one and divides by the number of onions in the sack.

And she writes something else down: **how many times he had to go to the walk-in fridge** for a bigger lunch box, because the one he had was too small. Each trip has a cost, and somebody will have to wash the boxes he leaves empty (the collector from chapter 22).

In the end, she doesn't rely on just one afternoon: she repeats the test on several days, with both knives, and only changes the kitchen's knife if the difference shows up **every** time.

## The question

Chapter 24 left us with two versions of `Shorten` that do the same thing with the dishes on the menu: one cuts bytes and the other cuts letters. Which one is faster, and by how much? If each run takes a slightly different time, how do you measure so that the number means something?

## The idea

| | In the kitchen | In Go |
|---|---|---|
| **the stopwatch** | the head chef, with the sack | a function `BenchmarkX(b *testing.B)` in a `_test.go`, and `go test -bench` |
| **the sack** | many onions, and divide | `for b.Loop() { … }`: many passes, and the time **per pass** (`ns/op`) |
| **the pantry doesn't count** | the stopwatch starts with the first onion | what goes before the loop isn't timed |
| **the trips to the fridge** | how many new lunch boxes | `-benchmem`: allocations per pass (`allocs/op`) and bytes (`B/op`) |
| **several days** | repeat and compare | `-count=10` and `benchstat` |
| **who takes up the time** | looking at where his afternoon goes | the profile: `-cpuprofile` and `go tool pprof` |

Measuring isn't looking at the clock once: it's **repeating** until chance evens out, and **comparing** two versions under the same conditions.

From this chapter on, the viewer understands benchmarks too. It runs them with `go test -bench`, as you would, but with `-benchtime=3x`, so that you can see **three passes** and not a billion, and with `-cpu=1`. Besides, its clock doesn't move: in the viewer each pass “takes no time”. The real times are in the text, measured on the computer where the chapter was written (a Xeon at 2.3 GHz, with two processors); on yours you'll get other numbers.

## Building it

### 1 · The first measurement

:::{tip} Predict
`testing` is going to make three passes. How many times does `bill := 95` run? And `Tip(bill)`?
:::

```go
package main

import "testing"

func Tip(bill int) int {
	return (bill + 5) / 10
}

func BenchmarkTip(b *testing.B) {
	bill := 95
	for b.Loop() {
		Tip(bill)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/25-medir-1.json","config":{"etiqueta":"go test -bench","idea":"A stopwatch that goes around and around.","titulo":"Timing the sack"}}
```

`bill := 95` runs **once**, and `Tip(bill)`, **three times**. `go test -bench .` looks for the functions that start with `Benchmark` (the `.` is a regular expression that matches them all) and calls `BenchmarkTip` just once, with a `*testing.B`, the stopwatch.

Everything happens in `b.Loop()`. The first time it's called it **sets the stopwatch to zero**: what comes before the `for`, the setup, doesn't count. After that it returns `true` as long as there are passes left, and when it reaches its target it stops the stopwatch, writes down the passes in `b.N` and returns `false`. `testing` decides what the target is: normally, as many passes as fit in one second (`-benchtime=1s`, the default); here, three (`-benchtime=3x`).

The line that matters is the one with the name: `BenchmarkTip`, the passes and how long **each one** took, on average. On this computer, without `-benchtime`:

```text
BenchmarkTip-2   	1000000000	         0.5310 ns/op
```

A billion passes (the most that `testing` makes), at half a nanosecond each. The `-2` is the number of processors the program uses (`GOMAXPROCS`); with `-cpu=1`, as in the viewer, it isn't there. The lines above (`goos`, `goarch`, `cpu`) say **where** it was measured, because a measurement without its machine doesn't say anything.

`b.Loop` arrived with Go 1.24, in February 2025. Before that you had to do it by hand.

### 2 · The old way: b.N

:::{tip} Predict
Now the loop goes from 0 to `b.N`. How many times does `testing` call `BenchmarkTip`? How many times does `bill := 95` run?
:::

```go
package main

import "testing"

func Tip(bill int) int {
	return (bill + 5) / 10
}

func BenchmarkTip(b *testing.B) {
	bill := 95
	for i := 0; i < b.N; i++ {
		Tip(bill)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/25-medir-2.json","config":{"etiqueta":"b.N","idea":"One run to test the waters and another one to measure.","titulo":"The sack, the old way"}}
```

`testing` calls `BenchmarkTip` **twice**, each time in its own goroutine, and `bill := 95` runs twice. The first time, with `b.N = 1`, to test the waters: one pass, and it looks at how long it took. From that it works out how many passes fit in one second and calls the function again **from the beginning** with a bigger `b.N`, here 3. With `-benchtime=1s` it may do several runs, each up to a hundred times bigger than the last, until one of them lasts a second.

In this style the stopwatch goes from the moment the function starts: the setup **does** count, and on every run. If it's expensive (reading a file, putting together a menu with a thousand dishes), you have to set the stopwatch to zero by hand once it's done, with `b.ResetTimer()`. With `b.Loop` there's no need, and the function is called just once.

Both styles use `b.N`, but in different ways: with `b.Loop`, `b.N` is 0 while the passes are being made and gets filled in at the end (in the viewer above: 1 before the loop, 0 while it goes around and 3 at the end). They don't mix: a `for b.Loop()` loop shouldn't look at `b.N`.

Today you write it with `b.Loop`, but you'll see `b.N` in almost all the code written before 2025. And there's one more difference, in the real times, that the viewer can't show you (section 8).

### 3 · The trips to the fridge

:::{tip} Predict
`dishes` starts out empty, with no room. To put in five dishes with `append`, how many times do you have to go to the fridge for more room? What is its capacity at the end?
:::

```go
package main

import "fmt"

func main() {
	menu := []string{"soup", "stew", "flan", "café", "wine"}
	var dishes []string
	for _, p := range menu {
		dishes = append(dishes, p)
	}
	fmt.Println(len(dishes), cap(dishes))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/25-medir-3.json","config":{"etiqueta":"append","idea":"Every time it doesn't fit, a bigger lunch box.","titulo":"A lunch box that gets too small","camara":true}}
```

Four trips, and the capacity ends up at 8. It's the `append` from chapter 6, seen from the fridge. When the dish doesn't fit, `append` asks the fridge for a bigger array, twice the size, copies into it what was there and adds the dish: capacity 1, 2, 4 and 8. Nobody points to the previous array anymore: it's garbage, an empty lunch box that stays in the fridge until the collector goes by (chapter 22).

Each trip is an **allocation** on the heap: asking for the room, copying what was there and, later, having the collector find it and free it. With five dishes it makes no difference. With a hundred thousand, in a function that is called a million times, it's almost all the program does.

The viewer shows the program without optimizing. Compiled as usual, the first `append` uses the 32-byte space that the compiler leaves on the stack (chapter 6), with room for two `string`s, and there are two trips: the ones for 4 and 8.

### 4 · With the room set aside

:::{tip} Predict
Now `dishes` is created with `make([]string, 0, len(menu))`. How many trips to the fridge?
:::

```go
package main

import "fmt"

func main() {
	menu := []string{"soup", "stew", "flan", "café", "wine"}
	dishes := make([]string, 0, len(menu))
	for _, p := range menu {
		dishes = append(dishes, p)
	}
	fmt.Println(len(dishes), cap(dishes))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/25-medir-4.json","config":{"etiqueta":"make","idea":"Asking up front for the lunch box you're going to need.","titulo":"A lunch box just the right size","camara":true}}
```

**None.** `make` asks up front for an array with room for 5 dishes, even though none of them is in it yet (length 0, capacity 5), and each `append` writes in the next slot, without copying anything. At the end, the capacity is just right, 5. And that array doesn't even go to the fridge: the compiler knows that `len(menu)` is 5 (the menu is written right there), and since `dishes` doesn't leave `main` (only its length and its capacity are looked at), it leaves it on the counter, on `main`'s stack (chapter 9's escape analysis). With `go build -gcflags=-m` it says so: `make([]string, 0, 5) does not escape`.

If `dishes` left the function (if it were returned, for example) or its size weren't known at compile time, it would be a trip to the fridge. Just one.

It's the most repeated piece of performance advice in Go: **if you know how many there are going to be, set the room aside**. But a piece of advice isn't a measurement. How much do you really gain?

### 5 · Measuring allocations: -benchmem

:::{tip} Predict
The two versions of `Shorten` from chapter 24 and the two ways of copying a menu of 100 dishes. Which one in each pair is faster? How many times faster?
:::

A package `kitchen` with the four functions (the ones from sections 3 and 4, with the menu as an argument, and the two versions of `Shorten`) and a benchmark for each of them:

```go
func BenchmarkShortenLetters(b *testing.B) {
	for b.Loop() {
		ShortenLetters("croquetas")
	}
}

func BenchmarkWithoutRoom(b *testing.B) {
	c := menu(100) // "plate 0" … "plate 99": the pantry, it doesn't count
	for b.Loop() {
		WithoutRoom(c)
	}
}
```

With `-benchmem`, each line also says how many allocations on the heap **each pass** makes (`allocs/op`) and how many bytes it asks for (`B/op`). On this computer:

```text
$ go test -bench . -benchmem
goos: linux
goarch: amd64
pkg: kitchen
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
BenchmarkShorten-2          	1000000000	         0.5294 ns/op	       0 B/op	       0 allocs/op
BenchmarkShortenLetters-2   	52845156	        22.79 ns/op	       0 B/op	       0 allocs/op
BenchmarkWithoutRoom-2      	  741882	      1641 ns/op	    4464 B/op	       8 allocs/op
BenchmarkWithRoom-2         	 1951884	       623.2 ns/op	    1792 B/op	       1 allocs/op
PASS
ok  	kitchen	4.177s
```

The answer from chapter 24: the `Shorten` with letters takes about **40 times** as long as the one with bytes. The one with bytes does almost nothing: `dish[:3]` is a piece of the same string, without copying or going over anything. The one with letters has to read the whole string and decode the UTF-8 to know where each letter starts (chapter 7). Neither of them goes to the fridge: the compiler was able to leave the `[]rune` on the counter. Even so, it's 23 nanoseconds: it takes more than 40 million dishes to lose one second. If the menu has the word `piña` in it, the fast one is **wrong**, and then it doesn't matter how long it takes.

With the menu, `WithRoom` makes **one** allocation per pass: 100 strings of 16 bytes, 1600, which the fridge rounds up to 1792, the next lunch box size. `WithoutRoom` makes 8 (the capacity keeps doubling: 1, 2, 4… up to 128), asks for more than twice as many bytes and takes almost three times as long.

Look at what we **haven't** done: compare two numbers on their own. A measurement of 1641 against 623 could be a coincidence (another program using the processor at that moment). How do you know that the difference is real?

### 6 · Comparing for real: -count and benchstat

:::{tip} Predict
A `Receipt` that writes the 100 dishes one per line, adding strings with `+=`. You replace it with one that uses `strings.Builder` (chapter 7). Can you tell the difference?
:::

The recipe for comparing two versions: measure the old one **ten times**, save the result, change the code, measure the new one ten times and give it all to **`benchstat`**:

```text
$ go test -run='^$' -bench . -benchmem -count=10 > old.txt
  (Receipt is changed)
$ go test -run='^$' -bench . -benchmem -count=10 > new.txt
$ benchstat old.txt new.txt
        │    old.txt    │               new.txt               │
        │    sec/op     │   sec/op     vs base                │
Receipt   10137.0n ± 2%   664.3n ± 6%  -93.45% (p=0.000 n=10)

        │    old.txt    │               new.txt                │
        │     B/op      │     B/op      vs base                │
Receipt   45.750Ki ± 0%   1.867Ki ± 0%  -95.92% (p=0.000 n=10)

        │   old.txt    │              new.txt               │
        │  allocs/op   │ allocs/op   vs base                │
Receipt   100.000 ± 0%   8.000 ± 0%  -92.00% (p=0.000 n=10)
```

`-run='^$'` keeps any normal test from running (no name matches “nothing”): only the benchmarks do. `-count=10` repeats each one ten times. `benchstat` is installed separately, with `go install golang.org/x/perf/cmd/benchstat@latest`.

For each version it gives the **median** of the ten measurements and, after the `±`, how much it can move (the confidence interval of the median). Then, the difference (`-93.45%`: about fifteen times faster) and **p**: the probability of seeing a difference like that if both versions were equally fast. If p is less than 0.05, the difference is taken as real. If not, `benchstat` prints `~`: no difference was seen. Comparing the same `Shorten` with itself gives `~ (p=0.425 n=10)`, as it should.

The version with `+=` allocates a new string **on every pass** of the `for`: 100 allocations. And each one copies everything there was: in all, that's almost 46 KiB of memory to write a receipt of 890 bytes (you'll see it in exercise 4). `strings.Builder` keeps growing like an `append`: 8 allocations.

::::{div}
:class: afondo
### 7 · Where the time goes: pprof

:::{tip} Predict
What does the `Receipt` with `+=` spend its time on: the `for`, adding the strings or something else?
:::

Measuring tells you **how much**. To know **where**, you ask for a profile: while it runs, the program stops 100 times per second and writes down which function it was doing each time. The functions that show up in the most samples are the ones that take up the time.

```text
$ go test -run='^$' -bench Receipt -cpuprofile cpu.out
$ go tool pprof -top -nodecount=8 cpu.out
Duration: 1.19s, Total samples = 1180ms (99.37%)
Showing nodes accounting for 590ms, 50.00% of 1180ms total
      flat  flat%   sum%        cum   cum%
     140ms 11.86% 11.86%      140ms 11.86%  runtime.memmove
      90ms  7.63% 19.49%     1170ms 99.15%  runtime.concatstrings
      90ms  7.63% 27.12%      100ms  8.47%  runtime.typePointers.next
      70ms  5.93% 33.05%       70ms  5.93%  runtime.gcmarknewobject
      60ms  5.08% 38.14%      190ms 16.10%  runtime.scanObject
      50ms  4.24% 42.37%      170ms 14.41%  runtime.(*sweepLocked).sweep
      50ms  4.24% 46.61%       80ms  6.78%  runtime.scanblock
      40ms  3.39% 50.00%       60ms  5.08%  runtime.(*spanSet).push
```

Two columns. **`flat`** is the time the function spends doing its own work; **`cum`** (cumulative), its own plus that of all the functions it calls. `runtime.concatstrings`, the function that does each `+=`, is in 99% of the samples: almost all the program does is add strings. Inside it, `memmove` is the copying of the bytes. And the rest of the list is **the collector**: `scanObject` and `scanblock` mark what is still alive, `sweep` sweeps up the garbage (chapter 22). The hundred strings that are thrown away on each pass have to be washed.

You read a profile from top to bottom, looking for the function **of yours** with the highest `cum`, and then you look at what it does inside. With `-memprofile mem.out` you get the same thing for allocations, and `go tool pprof -http=:8080 cpu.out` shows it in the browser, as a graph too. Samples are just that, samples: with 118 of them, a function that shows up in one or two may be a coincidence.
::::

::::{div}
:class: afondo
### 8 · When the compiler deletes the calculation

:::{tip} Predict
The functions from sections 1 and 2 measure the same thing, `Tip(95)`. Do they give the same time?
:::

No. On this computer:

```text
BenchmarkTip-2   	1000000000	         0.5310 ns/op    (with b.Loop)
BenchmarkTip-2   	1000000000	         0.1336 ns/op    (with b.N)
```

0.13 nanoseconds is less than a processor cycle lasts (at 2.3 GHz, a cycle is 0.43 ns): nothing is being calculated there. The compiler **puts** `Tip` inside the loop (`go test -gcflags=-m` says so: `inlining call to Tip`), sees that `(95 + 5) / 10` always gives 10 and that nobody uses the result, and deletes the calculation. What you measure with `b.N` is an empty `for`.

Before `b.Loop`, to avoid this, people stored the result in a package variable, a “sink” that the compiler can't throw away. `b.Loop` does it on its own: in a `for b.Loop()`, the compiler **keeps** the arguments and the results of the calls, even if nobody uses them. That's why with `b.Loop` you get half a nanosecond: the loop isn't empty anymore. But it's almost empty: the compiler already knows that the calculation always gives 10, and all each pass does is store that 10.

The lesson holds for any language with an optimizer (in the C book, chapter 21): a measurement that is too good to be true is usually a measurement of nothing.
::::

::::{div}
:class: afondo
### 9 · Crossing over to C: cgo

:::{tip} Predict
A tip calculated in C, called from Go. How much does the call cost, compared with the same calculation in Go?
:::

Go can call C functions, and that's what **cgo** is for. The C code goes in a comment right above `import "C"`, and whatever is declared there shows up in Go as if it came from a package called `C`:

```go
package main

/*
#include <stdlib.h>
#include <string.h>

int tip(int bill) {
	return (bill + 5) / 10;
}

size_t letters(const char *s) {
	return strlen(s);
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func main() {
	fmt.Println(C.tip(C.int(95)))
	dish := C.CString("croquetas")
	defer C.free(unsafe.Pointer(dish))
	fmt.Println(C.letters(dish))
}
```

It prints `10` and `9`. You need a C compiler (`gcc`) and `CGO_ENABLED=1`, which is the default if Go finds one. With `CGO_ENABLED=0`, the file isn't compiled: `build constraints exclude all Go files`. The types aren't Go's: a C `int` is `C.int`, and a C string is a pointer to bytes that end in a zero (chapter 8 of the C book). That's why `C.CString` **copies** the string to C memory, allocated with `malloc`, which Go's collector doesn't see: you have to free it by hand with `C.free`. If you forget, it's lost. And the executable no longer carries everything inside, the way the lunch box from chapter 1 did: `file` says that it's *dynamically linked*, with the system's C library.

And the price of crossing over? With benchmarks, on this computer:

```text
Go-2             0.5300n ± 4%    (Tip in Go: the compiler puts it inside the loop)
GoNotInlined-2    1.063n ± 1%    (the same one, with //go:noinline: a real call)
C-2               26.61n ± 1%    (C.tip)
CText-2           91.67n ± 1%    (C.CString, C.letters and C.free)
```

Calling C costs about **25 times** as much as a Go call that isn't put inside the loop, and some fifty times as much as one that is. The calculation is the same; what costs is **crossing over**. A goroutine has a small stack that grows (chapter 21), and C knows nothing about that: before going in, Go switches to the system thread's stack and lets the scheduler know that this goroutine is off to a place where nobody knows when it will be back, as in a system call. On the way back, the opposite. And Go's compiler can't put a C function inside anything. With a string, on top of that, there's the copy, the `malloc` and the `free`. `-benchmem` says `0 B/op` for all four: it doesn't count C's memory, because it isn't Go's.

That's why cgo is worth it for doing **a lot** of work in C at one time (a library that already exists: SQLite, one for images, one for calculations), and not for calling C a million times with small jobs. And that's why in Go almost everything is written in Go, even if there's a faster version in C.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Measuring | `BenchmarkX(b *testing.B)` and `go test -bench`, built in | the `timeit` module: `python -m timeit 'code'` | `#[bench]` only in *nightly*; in stable, a third-party package, such as `criterion` |
| How many passes | `testing` decides, until they fill a second | so does `timeit`: until they fill about 0.2 seconds, and it repeats 5 times | so does `criterion`, with statistics |
| Keeping the calculation from being deleted | `b.Loop` keeps arguments and results | not needed: Python hardly deletes anything | `std::hint::black_box(x)` |
| Allocations | `-benchmem` | `tracemalloc` | nothing built in: a counter or a tool |
| Comparing | `-count=10` and `benchstat` | by hand | `criterion` compares with the previous measurement |
| Where the time goes | `-cpuprofile` and `go tool pprof` | `cProfile` | `perf`, `valgrind`… third-party tools |
| Calling C | cgo: `import "C"`, and each call pays for crossing over | `ctypes`, or an extension written in C | `extern "C"`, and calling is `unsafe`; crossing over costs next to nothing |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** The most quoted sentence about performance is Donald Knuth's, in “Structured Programming with go to Statements” (*Computing Surveys*, December 1974): premature optimization is the root of all evil. But the paragraph goes on: you shouldn't pass up the 3% of the code that is critical, and to find it you have to **measure**, because by eye you almost always get it wrong. `pprof` comes from the performance tools that Google wrote for C++ (the *gperftools*), where it was a Perl program. Go 1 already came with a copy, and since 2014, with a version rewritten in Go. `b.Loop` arrived with Go 1.24, in February 2025 ([“More predictable benchmarking with testing.B.Loop”](https://go.dev/blog/testing-b-loop)).
- **Math.** A measurement is a random number: the real time plus some noise that changes every time. That's why you repeat it and sum it up. `benchstat` uses the **median**, which doesn't move if one measurement shoots up (a program that got in the way), and the **Mann-Whitney U** test: it sorts the 20 measurements of the two versions together and looks at whether those of one of them tend to end up in front. It doesn't assume that the noise has any particular shape, so it works for times, which don't follow a bell curve. And there's a trap: if you keep repeating until you get a difference, you'll end up getting one, by chance (exercise 8).
- **Back of the envelope.** Adding with `+=` costs as much as all the copies add up to: if each dish takes up $b$ bytes, pass $k$ copies $k \cdot b$, and in total $b\,(1 + 2 + \dots + n) = b\,n(n+1)/2$. With 100 dishes, about 50 times the final receipt; with 1000, about 500. It grows with $n^2$: it's **quadratic**. If you double the capacity, as `append` and `strings.Builder` do, what gets copied never goes over $2n\,b$: it grows with $n$.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/measuring","texto":"In Rust, measuring: the stopwatch, the optimizer that throws the calculation away and the profile with callgrind."},
{"libro":"c","ruta":"/chapters/performance","texto":"In C, performance with the cache: measuring misses with Cachegrind."},
{"libro":"haskell","ruta":"/chapters/measuring","texto":"In Haskell, measuring with laziness in the way: you have to force what you're timing."}
]}
```

## What is still missing

Now you know how to measure a function and find out where its time goes. But everything measured here is done by **a single cook**. The processor in this computer has two of them, and yours probably has more. If the job is big (counting all the words in a book), can it be split among several goroutines so that it finishes earlier? How much earlier? It's the first project (chapter 26): counting words, with goroutines, and **measuring it**.

## Exercises

1. **Predict.** With `-benchtime=5x`, how many times do `bill := 95` and `Tip(bill)` run in the version with `b.Loop` (section 1)? And in the one with `b.N` (section 2)?

2. **Predict.** With the menu from section 3, but with 20 dishes, how many times does `append` go to the fridge in the viewer, without optimizing, if `dishes` starts out empty? What is its capacity at the end? And compiled as usual?

3. **Write** the benchmarks for the two versions of `Shorten` with a dish that has an ñ, `"piña colada"`, and measure them with `-benchmem`. Does the one with bytes still win by a lot?

4. **Do the math.** The dishes are `"plate 0\n"` … `"plate 99\n"` (8 bytes for the first ten and 9 for the rest). How many bytes does the final receipt take up? How many are copied in total with `+=`, adding up what the receipt takes up after each pass?

5. **Fix it.** This benchmark also measures the setup. Fix it in two ways: with `b.ResetTimer` and with `b.Loop`.

   ```text
   func BenchmarkReceipt(b *testing.B) {
       dishes := make([]string, 100)
       for i := range dishes {
           dishes[i] = "plate " + strconv.Itoa(i)
       }
       for i := 0; i < b.N; i++ {
           Receipt(dishes)
       }
   }
   ```

6. **Measure.** `testing.AllocsPerRun(100, f)` says how many allocations `f` makes, on average, in 100 calls, and it can be used outside tests. How many does the `Receipt` with `strings.Builder` make? If `t.Grow(1000)` is called before the `for`, how many?

::::{div}
:class: afondo
7. **Read the profile.** In the profile from section 7, `runtime.scanObject` has 60 ms of `flat` and 190 ms of `cum`. What does each number mean? Why does the collector show up, if the program doesn't call it?

8. **Statistics.** Someone measures two identical versions with `-count=10`, sees `~`, and repeats and repeats until `benchstat` says `p=0.031`. Have they found an improvement? With a threshold of 0.05, how many comparisons of two identical versions would show a “difference” out of every 100, by pure chance?
::::

## Answers

1. With `b.Loop`: `bill := 95`, once, and `Tip`, five times. With `b.N`: `testing` calls the function twice (with `b.N = 1` and with `b.N = 5`), so `bill := 95` runs twice and `Tip`, six times (1 + 5).

2. Without optimizing, six trips (capacities 1, 2, 4, 8, 16 and 32) and a final capacity of 32: 20 don't fit in 16. Compiled as usual, four: the first `append` uses the 32-byte space on the stack (chapter 6), which already has room for two, and after that the ones for 4, 8, 16 and 32 go to the fridge.

3. For example:

   ```text
   func BenchmarkShortenPiña(b *testing.B) {
       for b.Loop() {
           Shorten("piña colada")
       }
   }

   func BenchmarkShortenLettersPiña(b *testing.B) {
       for b.Loop() {
           ShortenLetters("piña colada")
       }
   }
   ```

   It still wins by a lot (on this computer, 0.54 ns against 30.6: about 50 times), but now the one that wins is the one that is wrong: `Shorten("piña colada")` gives `"pi\xc3"`, half an ñ. First it has to be right; then, fast.

4. The final receipt: $10 \cdot 8 + 90 \cdot 9 = 890$ bytes. What gets copied is the sum of the sizes of the receipt after each pass: $8 + 16 + \dots + 80 = 440$ for the first ten, and $80 \cdot 90 + 9 \cdot (1 + 2 + \dots + 90) = 7200 + 36{,}855$ for the rest. In total, **44,495 bytes**: 50 times the receipt. `-benchmem` says 46,848 because each string goes into the next lunch box size up, a bit bigger.

5. With `b.ResetTimer`, the stopwatch is set to zero after the setup:

   ```text
       … (the same setup)
       b.ResetTimer()
       for i := 0; i < b.N; i++ {
           Receipt(dishes)
       }
   ```

   With `b.Loop`, you just change the loop: `for b.Loop() { Receipt(dishes) }`. Besides, the setup is done just once and not on every run.

6. With `strings.Builder`, **8** allocations (the text keeps growing, like an `append`). With `t.Grow(1000)`, **1**: all the room at once, like the `make` from section 4.

7. `flat`, 60 ms: the time in `scanObject`'s own code. `cum`, 190 ms: that time plus that of the functions it calls (such as `typePointers.next`, which looks for the pointers in each object). The collector gets going on its own when the fridge has grown enough since last time (chapter 22): the `Receipt` with `+=` throws away so much that it wakes it up again and again, and its work shows up in the profile mixed with the program's.

8. No. If they keep repeating until a difference shows up, one is almost certain to show up in the end: with a threshold of 0.05, about **5 out of every 100** comparisons of two identical versions show a “difference” by chance. The honest thing is to decide beforehand how many times you're going to measure (the `benchstat` documentation advises 10 or, better, 20) and stick with whatever you get.
