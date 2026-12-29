---
title: Errors
subtitle: if err != nil
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

Table seven orders octopus, and there's none left. The kitchen doesn't throw the plate on the floor or close the restaurant. It sends the ticket back with a **note**: “no octopus left”. The waiter reads it and decides: offer something else, or tell the table.

That note isn't a disaster. It's an answer like any other, and somebody has to read it.

## The question

How does a function say that it couldn't do its job, without panicking and without stopping the whole program?

## The idea

In Go, a function that can fail returns **two things**: what it was asked for and an **`error`**. If everything goes well, the error is `nil`. If not, it carries the note.

| You write | What it means |
|---|---|
| `n, err := strconv.Atoi(s)` | pick up the number and the note |
| `if err != nil { … }` | if there's a note, deal with it before moving on |
| `return 0, fmt.Errorf("no %s", dish)` | return a new note |
| `return p, nil` | all good: no note |

And there's nothing magical about `error`. It's an interface, like the ones in chapter 11, with a single method:

```text
type error interface {
    Error() string
}
```

Anything that can say what happened, with a string, is an `error`.

## Building it

### 1 · The note from the kitchen

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("4z")
	if err != nil {
		fmt.Println("not a number:", err)
		return
	}
	fmt.Println(n * 2)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-1.json","config":{"etiqueta":"error","idea":"Look at what's inside err: it isn't a string, it's a card with three fields.","titulo":"The ticket that comes back"}}
```

`strconv.Atoi` returns `0` and a note. The note is a `*strconv.NumError`: a card with the function that failed (`Atoi`), what it was given (`"4z"`) and the reason. To print it, `fmt.Println` calls its `Error` method, and you get `strconv.Atoi: parsing "4z": invalid syntax`.

What matters is the order: you look at `err` first, and only if it's `nil` do you use `n`. When there's an error, don't look at `n`: here it's `0`, and it doesn't mean anything.

### 2 · Returning an error

:::{tip} Predict
Someone orders bravas and octopus. What does each pass print?
:::

```go
package main

import "fmt"

func price(menu map[string]int, dish string) (int, error) {
	p, ok := menu[dish]
	if !ok {
		return 0, fmt.Errorf("no %s on the menu", dish)
	}
	return p, nil
}

func main() {
	menu := map[string]int{"tortilla": 8, "bravas": 6}
	for _, dish := range []string{"bravas", "octopus"} {
		p, err := price(menu, dish)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println(dish, p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-2.json","config":{"etiqueta":"fmt.Errorf","idea":"On each pass, err is nil or it isn't. Look at when.","titulo":"No octopus left"}}
```

`fmt.Errorf` makes a note out of a string, just as `fmt.Sprintf` makes a string. The bravas are there: `price` returns `6` and `nil`. The octopus isn't: it returns `0` and the note, and `main` prints `error: no octopus on the menu` and moves on to the next pass.

That's how almost every Go function that can fail is written: the error comes **last** among the things it returns, and whoever calls it looks at it **right away**.

### 3 · A custom error

Since `error` is an interface, any type with an `Error() string` method will do. That way a note can carry more than a string.

```go
package main

import (
	"fmt"
	"strconv"
)

type SoldOut struct {
	Dish   string
	Left   int
	Wanted int
}

func (e *SoldOut) Error() string {
	return "we only have " + strconv.Itoa(e.Left) + " " + e.Dish
}

func serve(dish string, left, wanted int) error {
	if wanted > left {
		return &SoldOut{dish, left, wanted}
	}
	return nil
}

func main() {
	err := serve("croquetas", 3, 5)
	fmt.Println(err)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-3.json","config":{"etiqueta":"Error()","idea":"Nobody writes err.Error(), but it gets called.","titulo":"Only three left"}}
```

`serve` returns a `*SoldOut` inside an `error`. It prints `we only have 3 croquetas`. But the note also keeps how many were ordered, and whoever receives it can use that: you'll see it in section 6.

Look at the end of `serve`: a plain `return nil`. It's exactly what chapter 11 recommended: if there's no error, return `nil`, not a `nil` pointer inside the interface.

### 4 · Passing the note up

Quite often, the function that receives an error doesn't know what to do with it. What it does then is return the error to its own caller, with a bit more context.

```go
package main

import (
	"errors"
	"fmt"
)

var ErrNotOnMenu = errors.New("not on the menu")

func price(menu map[string]int, dish string) (int, error) {
	p, ok := menu[dish]
	if !ok {
		return 0, ErrNotOnMenu
	}
	return p, nil
}

func bill(menu map[string]int, order []string) (int, error) {
	total := 0
	for _, dish := range order {
		p, err := price(menu, dish)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", dish, err)
		}
		total += p
	}
	return total, nil
}

func main() {
	menu := map[string]int{"tortilla": 8, "bravas": 6}
	_, err := bill(menu, []string{"bravas", "octopus"})
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNotOnMenu))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-4.json","config":{"etiqueta":"%w","idea":"The error goes up from price to bill, and from bill to main. Look at what each one adds to it.","titulo":"From the kitchen to the dining room"}}
```

`ErrNotOnMenu` is an error made in advance, with a name, so that it can be recognized. `price` returns it; `bill` wraps it with `%w`, which puts the dish in front of it, and returns it. `main` prints `octopus: not on the menu`.

`%w` does something more than join strings: it keeps the inner error inside. That's why `errors.Is(err, ErrNotOnMenu)` can open the wrapping, find it and say `true`. With `%v` instead of `%w`, the text would be the same, but `errors.Is` would give `false`.

### 5 · Looking at the error on the same line

In chapter 4 you saw that an `if` can start with an assignment. It's used a lot with errors:

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	order := []string{"2", "two", "3"}
	total := 0
	for _, s := range order {
		if n, err := strconv.Atoi(s); err != nil {
			fmt.Println("skipping", s)
		} else {
			total += n
		}
	}
	fmt.Println(total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-5.json","config":{"etiqueta":"if …; err","idea":"n and err only exist inside the if and its else.","titulo":"Handwritten tickets"}}
```

`n` and `err` are born in the `if` and disappear when it closes. That way they aren't left lying around, and nobody accidentally uses an `n` that wasn't valid. It prints `skipping two` and, at the end, `5`.

::::{div}
:class: afondo
### 6 · Taking the card out

:::{tip} Predict
`err` is an error wrapped with `%w`. Can you get to the fields of the `*SoldOut` inside it?
:::

```go
package main

import (
	"errors"
	"fmt"
	"strconv"
)

type SoldOut struct {
	Dish   string
	Left   int
	Wanted int
}

func (e *SoldOut) Error() string {
	return "we only have " + strconv.Itoa(e.Left) + " " + e.Dish
}

func main() {
	err := fmt.Errorf("table 4: %w", &SoldOut{"croquetas", 3, 5})
	var so *SoldOut
	if errors.As(err, &so) {
		fmt.Println("short by", so.Wanted-so.Left, so.Dish)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-6.json","config":{"etiqueta":"errors.As","idea":"The variable so starts out as nil. What does it point to afterward?","titulo":"What the note says"}}
```

`errors.Is` asks whether **one particular error** is inside. `errors.As` asks whether there's **an error of a certain type** inside and, if there is, leaves it in the variable you pass it (that's why it receives `&so`, its address: chapter 9). Here `so` ends up pointing to the card inside, and the program prints `short by 2 croquetas`.

It's the type `switch` from chapter 11, except that it also looks inside the wrappings.

### 7 · When you can't go on

An error is for what **can happen**: a dish that isn't there, a badly written number. A **panic** is for what should never happen, such as reading box 5 of a slice of two. Even so, you can stop a panic before it stops the program:

```go
package main

import "fmt"

func charge(tables []int, i int) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("couldn't charge: %v", r)
		}
	}()
	return tables[i] * 2, nil
}

func main() {
	fmt.Println(charge([]int{10, 20}, 5))
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/12-errores-7.json","config":{"etiqueta":"recover","idea":"The panic never gets to main: the deferred function stops it.","titulo":"The register that doesn't go down"}}
```

`tables[5]` panics. Before it stops, `charge` does what it had pending (chapter 5): the function in the `defer`. Inside it, `recover()` stops the panic and returns what caused it. The function turns that into an error and stores it in `err`, the named result of `charge`. It prints `0 couldn't charge: runtime error: index out of range [5] with length 2`.

Use it sparingly. In Go, the normal thing is to return errors; `recover` is left for cases such as a server, which shouldn't go down altogether because a single request fails.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Something goes wrong | an `error` is returned | an exception is raised | a `Result` is returned |
| If nobody looks at it | it gets lost without a warning | it goes up on its own and, if nobody catches it, stops the program | the compiler warns you |
| Passing it up | by hand: `return 0, err` | it goes on its own | with `?` |
| Adding context | `fmt.Errorf("…: %w", err)` | `raise … from e` | `map_err`, or with libraries |
| What should never happen | `panic` | just another exception | `panic!` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Go, `strconv.Atoi("4z")` on its own, without picking anything up, compiles; in Rust, an unused `Result` gives the warning `unused Result that must be used`.
:::

## Connections

- **History.** On June 4, 1996, the first Ariane 5 broke up in the air on its maiden flight, about 40 seconds after its engine was ignited. According to [the report](https://csapp.cs.cmu.edu/2e/docs/ariane5rep.html) of the inquiry board, chaired by the mathematician Jacques-Louis Lions, the navigation computer converted a 64-bit number to a 16-bit integer, and it didn't fit: chapter 3. That conversion wasn't protected; nobody dealt with the error, and the computer shut itself down, as its specification told it to. The backup had shut down a fraction of a second earlier, for the same reason. After that, the main computer read as flight data what were in fact diagnostic messages.
- **History, again.** In 2015, Rob Pike wrote [“Errors are values”](https://go.dev/blog/errors-are-values): since errors are values, you can program with them, and not just check whether they're `nil`.
- **Math.** The square root isn't defined for negative numbers: it's a **partial function**. Returning a value and an error makes it total: there's an answer for every input, even if sometimes the answer is “it can't be done”.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/option","texto":"Option and Result: the package that may turn up empty or with a note explaining why, and the ?."},
{"libro":"python","ruta":"/chapters/exceptions","texto":"Exceptions that go up on their own until somebody catches them with try."}
]}
```

## What is still missing

In section 7, the function in the `defer` has no name, is written inside `charge` and changes `err`, which is a variable of `charge`. How can a function see and change the variables of the function around it, even after that one has finished its job? And if you keep a function like that to use it later, what does it take along?

## Exercises

1. **Half.** Write `func half(n int) (int, error)` so that it returns an error if `n` is odd. Try it with 8 and with 7.

2. **Predict.** What does it print?

   ```text
   n, err := strconv.Atoi("12")
   fmt.Println(n, err)
   ```

3. **Predict.** What does it print? Why do you need `var ErrNotOnMenu = errors.New(…)` outside the functions?

   ```text
   fmt.Println(errors.New("octopus") == errors.New("octopus"))
   ```

4. **Fix it.** This function swallows the error: with `"three"` it adds 0 without saying anything. Change it so that it returns an `error` as well.

   ```text
   func sum(a, b string) int {
       x, _ := strconv.Atoi(a)
       y, _ := strconv.Atoi(b)
       return x + y
   }
   ```

5. **`%w` or `%v`.** With the `ErrNotOnMenu` from section 4, what does it print?

   ```text
   e1 := fmt.Errorf("table 2: %w", ErrNotOnMenu)
   e2 := fmt.Errorf("table 2: %v", ErrNotOnMenu)
   fmt.Println(errors.Is(e1, ErrNotOnMenu), errors.Is(e2, ErrNotOnMenu))
   ```

6. **Your own error.** Write `type Closed struct { Hour int }` with an `Error` method that says `closed since 23`, and a function `open(hour int) error` that returns it if the hour is 23 or later.

::::{div}
:class: afondo
7. **Two wrappings.** Does `errors.As` find the `*SoldOut`? What does it print?

   ```text
   e1 := fmt.Errorf("table 4: %w", &SoldOut{"croquetas", 3, 5})
   e2 := fmt.Errorf("Saturday: %w", e1)
   var so *SoldOut
   fmt.Println(errors.As(e2, &so), e2)
   ```

8. **Without a panic.** With the `charge` from section 7, what does `fmt.Println(charge([]int{10, 20}, 1))` print? Does the function in the `defer` do anything?
::::

## Answers

1. With 8 it gives `4 <nil>`; with 7, `0 7 is odd`.

   ```text
   func half(n int) (int, error) {
       if n%2 != 0 {
           return 0, fmt.Errorf("%d is odd", n)
       }
       return n / 2, nil
   }
   ```

2. `12 <nil>`. There's no error: `err` is `nil`, and that's how `Println` prints it.
3. `false`. Each `errors.New` makes a new note, somewhere else, even if it says the same thing. To be able to recognize an error you have to make it just once, with a name, and compare with that one.
4. For example:

   ```text
   func sum(a, b string) (int, error) {
       x, err := strconv.Atoi(a)
       if err != nil {
           return 0, err
       }
       y, err := strconv.Atoi(b)
       if err != nil {
           return 0, err
       }
       return x + y, nil
   }
   ```

   With `"2"` and `"three"` it returns `0` and `strconv.Atoi: parsing "three": invalid syntax`.

5. `true false`. With `%v` only the text is copied, and the inner error is lost.
6. For example:

   ```text
   type Closed struct {
       Hour int
   }

   func (c Closed) Error() string {
       return "closed since " + strconv.Itoa(c.Hour)
   }

   func open(hour int) error {
       if hour >= 23 {
           return Closed{23}
       }
       return nil
   }
   ```

   `fmt.Println(open(20), open(23))` prints `<nil> closed since 23`.

::::{div}
:class: afondo
7. Yes: `errors.As` opens every wrapping. It prints `true Saturday: table 4: we only have 3 croquetas`.
8. `40 <nil>`. There's no panic: the function in the `defer` still runs when `charge` finishes, but `recover()` returns `nil` and it doesn't go into the `if`.
::::
