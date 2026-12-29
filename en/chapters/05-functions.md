---
title: Functions
subtitle: A recipe with a name
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In a restaurant kitchen, the head chef shouts: “One bravas for table four!” (Bravas are fried potatoes in a spicy sauce.) Nobody asks how they're made. The recipe is written on a card, with its name, and whoever makes it only needs to know **who it's for** and **how many servings**. They make it in their own corner of the counter and they hand back a dish.

The next day, another ticket: “One bravas for table nine!” It's the same card, with different data. Nobody writes the recipe again.

## The question

How do you give a name to a piece of code, so that you can use it as many times as you need, with different data each time?

## The idea

With a **function**: a piece of code with a name.

- It receives some data, its **parameters**.
- It works in its own corner of memory, its **frame**, with its own variables.
- When it's done, it **returns** a result with `return`, and its frame is erased.

| Piece | In `func gcd(a, b int) int` |
|---|---|
| The name | `gcd` |
| The data it receives | `a` and `b`, both `int` |
| What it returns | an `int` |

You've been using one since chapter 1: `main`. Go always starts there.

## Building it

### 1 · Giving Euclid a name

This is Euclid's loop from chapter 4, now with a name. It's used twice, with different numbers.

:::{tip} Predict
While `gcd` is working, how many frames will there be in memory?
:::

```go
package main

import "fmt"

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func main() {
	x := gcd(48, 36)
	fmt.Println(x)
	fmt.Println(gcd(100, 75))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-1.json","config":{"etiqueta":"func","idea":"Watch the stack: when it's called, gcd's frame goes on top of main's. When it's done, it disappears.","titulo":"Euclid, with a name"}}
```

Two: the one for `main`, at the bottom, waiting, and the one for `gcd`, on top, working. They're like a **stack of plates**: the one you use is the top one.

The second call starts from scratch. Its `a` and its `b` are new, and it remembers nothing about the first one.

Notice the order, too. Go starts running line 15, sees that it's missing a piece of data, goes to `gcd` to get it, and comes back **halfway through the line** to finish it.

### 2 · It takes a copy

:::{tip} Predict
Which number does this program print?
:::

```go
package main

import "fmt"

func double(servings int) {
	servings = servings * 2
}

func main() {
	servings := 5
	double(servings)
	fmt.Println(servings)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-2.json","config":{"etiqueta":"copy","idea":"There are two variables called servings. Compare their addresses.","titulo":"Double doesn't double"}}
```

It prints 5. When you call the function, Go **copies** the value into `double`'s frame. There are two `servings`, in two different places in memory, and `double` changes its own, which is erased when it's done.

If you want the result, have the function return it:

```text
func double(servings int) int {
    return servings * 2
}
```

and then `servings = double(servings)`. There's another way to change the variable outside, with its address: that's chapter 9.

### 3 · Two results

Splitting 10 servings into groups of 3 gives two answers: how many tables you can serve and how many servings are left over. In Go, a function can return both at once.

```go
package main

import "fmt"

func split(servings, perTable int) (int, int) {
	return servings / perTable, servings % perTable
}

func main() {
	tables, leftOver := split(10, 3)
	fmt.Println(tables, leftOver)
	_, remainder := split(17, 5)
	fmt.Println(remainder)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-3.json","config":{"etiqueta":"two","idea":"What it returns goes, in order, to the variables on the left.","titulo":"Quotient and remainder"}}
```

The results go in parentheses, `(int, int)`, and you collect them with as many variables as there are results. The underscore, `_`, is a trash can: that's where what you don't want to keep goes.

If you put only one variable, `x := split(10, 3)`, it doesn't compile: Go tells you that the function returns two values. You'll see this a lot from chapter 12 on, where almost all functions return a result and an error.

### 4 · Every path ends in a `return`

```go
package main

import "fmt"

func seat(people int) string {
	if people <= 2 {
		return "bar"
	} else if people <= 6 {
		return "table"
	}
}

func main() {
	fmt.Println(seat(9))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-4.json","config":{"etiqueta":"does not compile","idea":"With 9 people, what would seat return?","titulo":"A dead end"}}
```

With 9 people neither of the two conditions is true, and `seat` would get to the end with nothing to return. Go sees it before running anything: if a function promises a result, **all** its paths have to end in a `return`. You fix it with an `else` that returns `"back room"`.

### 5 · Leaving it for the end

When a restaurant closes there are things you can't forget: turning off the burners, locking the door. With `defer` you write them down **at the beginning**, and Go does them **at the end**, when the function finishes.

:::{tip} Predict
In what order are the four sentences printed?
:::

```go
package main

import "fmt"

func service() {
	fmt.Println("Open")
	defer fmt.Println("Lock the door")
	defer fmt.Println("Turn off the burners")
	fmt.Println("Serve")
}

func main() {
	service()
	fmt.Println("The end")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-5.json","config":{"etiqueta":"defer","idea":"You can see what is pending in service's frame. Notice the order in which things are written down and the order in which they're done.","titulo":"Closing the restaurant"}}
```

What is pending is done **from last to first**: the stack of plates again. It makes sense: the last thing you opened is the first thing you close.

### 6 · No matter what

The beauty of `defer` is that it always happens, even if the function panics. Here comes the division by zero from chapter 3 again.

```go
package main

import "fmt"

func perTable(sales, tables int) int {
	defer fmt.Println("Register closed")
	return sales / tables
}

func main() {
	fmt.Println(perTable(100, 0))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-6.json","config":{"etiqueta":"panic","idea":"The program crashes on line 7. Does the register get closed?","titulo":"Closing even if it crashes"}}
```

Before stopping, Go does what is pending. That's why, as soon as you open something (a file, a connection, a lock), you write the `defer` that closes it right below. That way it isn't forgotten, whichever way the function exits.

### 7 · A function that calls itself

There's another way to tell Euclid's story. The greatest common divisor of `a` and `b` is also the greatest common divisor of `b` and the remainder; and if `b` is 0, it's `a`. That, written just as it sounds, is a function that uses itself: a **recursive** function.

:::{tip} Predict
How many `gcd` frames will there be at once, at most?
:::

```go
package main

import "fmt"

func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}

func main() {
	fmt.Println(gcd(48, 36))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-7.json","config":{"etiqueta":"recursion","idea":"Each call puts one more plate on the stack. Then they come off, from top to bottom.","titulo":"Euclid, again"}}
```

Three frames of `gcd`, each with its own `a` and its own `b`. The top one finds the answer, 12, and passes it to the one below, which returns it as it is, and so on down to `main`.

There's no loop, and yet the steps repeat. What matters is that each call is **smaller** than the one before, and that there is a case where the function doesn't call itself again: here, `b == 0`.

::::{div}
:class: afondo
### 8 · Details for professionals

**`defer` writes down the values on the spot.** What is done at the end is done with the data from when the `defer` was written down, not with the data from the end.

```go
package main

import "fmt"

func main() {
	tables := 3
	defer fmt.Println("Tables at opening:", tables)
	tables = 8
	fmt.Println("Tables now:", tables)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/05-funciones-8.json","config":{"etiqueta":"on the spot","idea":"When the defer is written down, tables is 3.","titulo":"A photo from opening time"}}
```

**The stack grows on its own.** Each goroutine starts with a small stack, 2 KB, and Go makes it bigger when needed, up to 1 GB on a 64-bit computer. That's why recursion can go very deep in Go. But if it never gets to the case that stops, the stack runs out and the program crashes: that's exercise 8.

**Named results.** Results can have names, `func split(r, p int) (tables, leftOver int)`, and they start at zero, like any variable. It's useful for documenting what each one is. A bare `return` returns whatever they are at that moment, but in long functions that is confusing: it's better to always say what you're returning.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Defining it | `func f(a, b int) int {` | `def f(a, b):` | `fn f(a: i64, b: i64) -> i64 {` |
| Returning two | `return q, r` | `return q, r` | `(q, r)` |
| Collecting two | `q, r := f()` | `q, r = f()` | `let (q, r) = f();` |
| Throwing one away | `_, r := f()` | `_, r = f()` | `let (_, r) = f();` |
| Doing it on the way out | `defer` | `try`… `finally` | when the block ends, `Drop` |
| Recursion up to | 1 GB of stack | 1000 calls | whatever the system gives |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, 1000 is the default limit; on Linux, Rust's stack is 8 MB.
:::

## Connections

- **Math.** A recursive function is a definition by recurrence, like the ones you prove things about by induction: the case that stops is the base case, and the smaller call, the induction step. The line `return gcd(b, a%b)` is exactly the theorem you saw in chapter 4.
- **History.** The call stack has inventors. In the mid-1950s, in Munich, Friedrich L. Bauer and Klaus Samelson came up with a memory in which the last thing in is the first thing out, and they patented it. They called it *Keller*, cellar. In 1988, Bauer received the IEEE's [Computer Pioneer Award](https://history.computer.org/pioneers/bauer.html) for it.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/functions","texto":"A function returns only one thing: for two, you have to pass it addresses."},
{"libro":"rust","ruta":"/capitulos/funciones","texto":"The same stack of frames, and two results in a tuple."},
{"libro":"haskell","ruta":"/capitulos/recursion","texto":"No loops: here recursion is the way to repeat."},
{"libro":"python","ruta":"/chapters/functions","texto":"Parameters with default values and with names, which Go doesn't have."}
]}
```

## What is still missing

The restaurant has twelve tables, and at closing time you want the sales of each one. Twelve variables, `sales1`, `sales2`… `sales12`? And a function to add them up, with twelve parameters? And what if tomorrow you open a patio with eight more tables? You need to keep **a row of values** under a single name.

## Exercises

1. **Is it even?** Write `func isEven(n int) bool` and use it to print whether 7 and 10 are even.

2. **Predict.** What does this program print?

   ```text
   func change(tables int) int {
       tables = tables + 1
       return tables
   }

   func main() {
       tables := 4
       change(tables)
       fmt.Println(tables)
       tables = change(tables)
       fmt.Println(tables)
   }
   ```

3. **The bill.** Write `func bill(people, price int) int`, which returns what a table pays. Use it for a table of 4 with a set menu at €15.

4. **Hours and minutes.** In chapter 3, 200 minutes were 3 h and 20 min. Write `func hours(minutes int) (int, int)`, which returns both things.

5. **The order of what is pending.** What does this function print?

   ```text
   func closing() {
       defer fmt.Println("1")
       defer fmt.Println("2")
       defer fmt.Println("3")
       fmt.Println("Closing")
   }
   ```

6. **Factorial.** The factorial of 5 is $5 \cdot 4 \cdot 3 \cdot 2 \cdot 1$. Write it as a recursive function, knowing that the factorial of $n$ is $n$ times the factorial of $n - 1$, and that the factorial of 0 is 1.

::::{div}
:class: afondo
7. **A `defer` in each pass.** What does it print?

   ```text
   func main() {
       for i := range 3 {
           defer fmt.Println(i)
       }
       fmt.Println("Outside the loop")
   }
   ```

8. **No case that stops.** What happens when this runs?

   ```text
   func count(n int) int {
       return count(n + 1)
   }

   func main() {
       fmt.Println(count(1))
   }
   ```
::::

## Answers

1. With the remainder:

   ```text
   func isEven(n int) bool {
       return n%2 == 0
   }
   ```

   `fmt.Println(isEven(7), isEven(10))` prints `false true`.

2. It prints 4 and then 5. The first call works with a copy and its result isn't kept anywhere. The second call's result is.
3. One line is enough:

   ```text
   func bill(people, price int) int {
       return people * price
   }
   ```

   `bill(4, 15)` gives 60.

4. With `/` and `%`:

   ```text
   func hours(minutes int) (int, int) {
       return minutes / 60, minutes % 60
   }
   ```

   `h, m := hours(200)` leaves `h = 3` and `m = 20`.

5. `Closing`, and then `3`, `2` and `1`: what is pending, from last to first.
6. Just like the recursive `gcd`, with its case that stops:

   ```text
   func factorial(n int) int {
       if n == 0 {
           return 1
       }
       return n * factorial(n-1)
   }
   ```

   `factorial(5)` gives 120.

::::{div}
:class: afondo
7. `Outside the loop`, and then `2`, `1` and `0`. Each `defer` writes down the value of `i` in its pass, and when `main` finishes they're done from last to first.
8. Each call puts one more frame on the stack, and none of them finishes. When the stack reaches 1 GB, Go stops the program with `goroutine stack exceeds 1000000000-byte limit` and `fatal error: stack overflow`.
::::
