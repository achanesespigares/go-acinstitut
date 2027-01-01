---
title: Numbers and conversions
subtitle: When they don't fit
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

At the bar there is a machine that gives each order a number. It's one of the old ones, with two wheels: 00, 01, 02… Order 98 gets number 98, and order 99 gets number 99.

What about the next one? The machine doesn't break or warn anyone. It gives out **00**. And if there's still a dish from the first round in the kitchen, there are two orders with the same number.

## The question

What does a program do with a number that doesn't fit in the space it has?

## The idea

A byte can be in 256 different states, so 256 numbers fit in a one-byte variable. Not one more. Go has integer types of several sizes, and the name tells you which: `int8` is 8 bits, which is one byte.

| Type | Bytes | The smallest | The largest |
|---|---|---|---|
| `uint8` | 1 | 0 | 255 |
| `int8` | 1 | −128 | 127 |
| `int16` | 2 | −32,768 | 32,767 |
| `int32` | 4 | −2,147,483,648 | 2,147,483,647 |
| `int64` and `int` | 8 | about −9.2 quintillion | about 9.2 quintillion |

The `u` in `uint8` comes from *unsigned*: it doesn't hold negatives and, in exchange, it goes higher. There are also `uint16`, `uint32` and `uint64`.

:::{important} A number that goes too far wraps around
When a calculation goes beyond its type, Go doesn't complain. The number **wraps around**, like the order machine.
:::

You'll almost always use `int`, and 9.2 quintillion is an awful lot. But it's good to know where the edge is.

## Building it

### 1 · Dividing: the quotient and the remainder

Before we get to the edges, let's do some math. There are 17 croquetas, the little croquettes no Spanish bar can do without, and 5 plates.

```go
package main

import "fmt"

func main() {
	croquetas := 17
	plates := 5
	fmt.Println("On each plate:", croquetas/plates)
	fmt.Println("Left over:", croquetas%plates)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-1.json","config":{"etiqueta":"/ and %","idea":"With integers, a division gives you two things: what each one gets and what is left over.","titulo":"The croquetas"}}
```

`/` gives the quotient and `%` gives the remainder. As in school, multiplying and dividing come before adding and subtracting, and what's in parentheses comes before everything else. Among `*`, `/` and `%`, you go from left to right.

There are also shortcuts for changing a variable based on the value it already has:

| You write | It means |
|---|---|
| `count += 2` | `count = count + 2` |
| `count *= 3` | `count = count * 3` |
| `count++` | `count = count + 1` |
| `count--` | `count = count - 1` |

### 2 · Changing bowls

In chapter 2 you saw that an `int` and a `float64` don't mix, and that you have to convert. You write the type you want to get to and, in parentheses, the value. Ten euros split among four:

:::{tip} Predict
Lines 8 and 9 look very much alike. Will they give the same thing?
:::

```go
package main

import "fmt"

func main() {
	euros := 10
	people := 4
	late := float64(euros / people)
	early := float64(euros) / float64(people)
	fmt.Println(late, early)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-2.json","config":{"etiqueta":"float64( )","idea":"One converts after dividing. The other one converts before.","titulo":"Arriving late"}}
```

Line 8 arrives late. First it does `euros / people`, which with two integers gives 2, and by the time it converts the result, the decimals are already lost. **Convert before you divide.**

The other way around, from decimal to integer, `int` **cuts off** the decimals, without rounding. With `price := 7.99`, `int(price)` is 7. To round, there's `math.Round(price)`, from the `math` package, which gives 8.

### 3 · The order machine

A `uint8` goes up to 255.

:::{tip} Predict
Which number will it give after 255?
:::

```go
package main

import "fmt"

func main() {
	var order uint8 = 254
	order++
	fmt.Println("Order", order)
	order++
	fmt.Println("Order", order)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-3.json","config":{"etiqueta":"uint8","idea":"Look at the only byte in order: fe, ff and then…","titulo":"255 + 1","notas":{"4":"`order` is now `0`. The byte was full, `ff`, and it has wrapped around."}}}
```

From 255 it goes to 0. No error, no warning: the program keeps going as if nothing had happened.

### 4 · The edge of `int`

With 8 bytes the same thing happens; the edge is just farther away. This is the largest `int` there is.

```go
package main

import "fmt"

func main() {
	big := 9223372036854775807
	fmt.Println(big)
	big++
	fmt.Println(big)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-4.json","config":{"etiqueta":"int","idea":"One is added to the largest of them all.","titulo":"The largest integer and one more","notas":{"3":"`big` is now `-9223372036854775808`: from the largest number it has jumped to the smallest."}}}
```

The largest one plus one gives the **smallest**. Signed numbers sit on a circle: when you go past the last positive one, you come in through the first negative one.

### 5 · If Go sees it coming, it doesn't compile

There is one case in which Go does complain: when the number is written in the program and the compiler can do the math.

```go
package main

import "fmt"

func main() {
	var order uint8 = 300
	fmt.Println(order)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-5.json","config":{"etiqueta":"does not compile","idea":"Three hundred doesn't fit in a byte, and that is known before starting.","titulo":"A 300 that doesn't fit","traduce":{"cannot use 300 (untyped int constant) as uint8 value in variable declaration (overflows)":"300 can't be stored in a `uint8`, because it goes over"}}}
```

What the compiler does is look at constants. It knows nothing about variables: their value is only known when the program is running, and by then nobody is watching anymore.

### 6 · Making it fit by force

If the 300 is in a variable, and you ask for the conversion, Go obeys.

:::{tip} Predict
What will be left? Hint: $300 = 256 + 44$.
:::

```go
package main

import "fmt"

func main() {
	total := 300
	order := uint8(total)
	fmt.Println(order)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-6.json","config":{"etiqueta":"uint8( )","idea":"Compare the bytes of the two variables.","titulo":"From eight bytes to one"}}
```

Of the 8 bytes in `total`, `uint8` keeps the first one, `2c`, and throws the rest away. That byte is 44, which is what is left when you take a full lap of 256 away from 300.

That's why Go makes you write the conversions. It isn't to annoy you: something can get lost in each one, and Go wants it on record that you asked for it.

### 7 · Decimals have an edge too

A `float64` has 8 bytes, and you can't write just any decimal with them. A coffee for 10 cents and a pastry for 20 (it's a very cheap bar):

```go
package main

import "fmt"

func main() {
	coffee := 0.1
	pastry := 0.2
	total := coffee + pastry
	fmt.Println(total)
	fmt.Println(total == 0.3)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-7.json","config":{"etiqueta":"float64","idea":"The two equals signs, ==, ask whether two things have the same value.","titulo":"Thirty cents and a bit"}}
```

It isn't a bug in Go. The computer writes numbers in base 2, and in base 2, 0.1 never ends, just as in base 10 $\tfrac{1}{3} = 0.333…$ never ends. It stores the closest one that fits, and sometimes it shows.

:::{important} Money, in cents
Two decimals are never compared with `==`. And money is counted in cents, with an `int`: 10 + 20 is 30, exactly.
:::

### 8 · Dividing by zero

There's one calculation left that has no answer. One Sunday, the restaurant is empty and someone works out how much each table has spent.

```go
package main

import "fmt"

func main() {
	sales := 100
	tables := 0
	fmt.Println("Per table:", sales/tables)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/03-numeros-8.json","config":{"etiqueta":"panic","idea":"It compiles, because the zero is in a variable. The trouble comes later.","titulo":"A Sunday without tables"}}
```

There's no wrapping around here: the program panics, `integer divide by zero`.

::::{div}
:class: afondo
### 9 · Beyond the edge

**The limits, by name.** You don't have to learn them: `math.MaxInt64`, `math.MinInt64`, `math.MaxUint8` and company are in the `math` package.

**No limit.** If you really need an enormous number, the `math/big` package makes them as long as will fit in memory. An `int` goes up to $20!$; from $21!$ on, it wraps around. With `big`:

```text
f := big.NewInt(1)
f.MulRange(1, 30)
fmt.Println(f)      // 265252859812191058636308480000000
```

That's $30!$, with all its digits. In exchange, each calculation costs more time and more memory.

### 10 · By zero, with decimals

With `float64`, dividing by zero is not a panic. With `a := 0.0`:

| Calculation | Gives | Read as |
|---|---|---|
| `1/a` | `+Inf` | infinity |
| `-1/a` | `-Inf` | minus infinity |
| `a/a` | `NaN` | *not a number* |

`NaN` has a quirk: it isn't equal to anything, not even to itself. With `x := a/a`, the comparison `x == x` gives `false`.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| 255 + 1 in one byte | 0, without warning | There are no one-byte integers: the integer grows | A panic; with `-O`, 0 |
| The largest integer | `int`: about 9.2 quintillion | There isn't one | It depends on the type; the usual one, `i32`, goes up to about 2.1 billion |
| 7.99 to an integer | 7 | 7 | 7 |
| −7 divided by 2, as integers | −3 | −4 | −3 |
| 0.1 + 0.2, in two variables | 0.30000000000000004 | 0.30000000000000004 | 0.30000000000000004 |

Checked with Go 1.27, Python 3.13 and Rust 1.97. The row with the decimals is the same in all three: it doesn't depend on the language, but on the processor.
:::

## Connections

- **Math.** Wrapping around is **modular arithmetic**, the arithmetic of clocks. A `uint8` calculates modulo 256: $255 + 1 \equiv 0$. And it explains the negatives: $-1 \equiv 255 \pmod{256}$, so both are stored with the same byte, `ff`. `uint8` and `int8` aren't two ways of calculating, but two ways of reading.
- **History.** YouTube's view counter was a 32-bit integer: it went up to 2,147,483,647. In December 2014, *Gangnam Style* [went past that](https://guinnessworldrecords.com/world-records/381953-first-youtube-video-to-require-a-64-bit-counter), and YouTube announced that it had moved to 64 bits. With 64, it will last for quite a while.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/expressions","texto":"The same wrapping around, but here it's a panic, and there is a different function for each thing you may want."},
{"libro":"c","ruta":"/chapters/expressions","texto":"Going too far with a signed integer doesn't wrap around: it's lawless territory."},
{"libro":"haskell","ruta":"/chapters/types","texto":"Two integers to choose from: `Int`, which wraps around, and `Integer`, which never runs out."},
{"libro":"sage","ruta":"/chapters/exact-and-approximate","texto":"Exact numbers: a third is a third, and one tenth plus two tenths is three."}
]}
```

## What is still missing

The program for the Sunday without tables knew how to divide, but it didn't know how to **look first**. Any waiter would: if there are tables, divide; if there aren't, say that nobody came. So far, programs always run all their lines, from top to bottom. How do you tell one to **choose**?

## Exercises

1. **The euro and the seven.** One euro is 100 cents. If you split it among 7 people, how many whole cents does each one get, and how many are left over? Say which two calculations in Go work it out.

2. **From left to right.** What does `fmt.Println(2+3*4, (2+3)*4, 100/8*8, 100*8/8)` print? Why are the last two different?

3. **The movie.** A movie is 200 minutes long. Write a program that, starting from `minutes := 200`, says `3 h 20 min`.

4. **The average.** The grades are 7, 8 and 8, stored as `int`. Write the calculation that gives the average with decimals.

5. **Wrapping around.** What are `a` and `b` at the end?

   ```text
   var a uint8 = 250
   a += 10
   var b int8 = 100
   b += 100
   ```

6. **Three coffees.** At 1.10 euros each, `coffee := 1.1` and `coffee * 3` doesn't give exactly 3.3. Rewrite it in cents, with integers, so that it says `3 euros and 30 cents`.

::::{div}
:class: afondo
7. **Five hours earlier.** It's 2 in the morning and you want to know what time it was 5 hours ago. In Go, `(2-5)%24` gives −3: the remainder takes the sign of the first number. Find a calculation that always gives a number between 0 and 23.

8. **The detective.** `a` and `b` are `uint8`, and they're 200 and 100. You store `sum := a + b`. How can you tell, looking only at `sum` and `a`, that it has wrapped around? Does it always work?
::::

## Answers

1. Each one gets 14 and 2 are left over: `100/7` and `100%7`.
2. `14 20 96 100`. `100/8*8` does `100/8` first, which gives 12 because the decimals are lost, and 12 times 8 is 96. `100*8/8` multiplies before dividing and loses nothing.
3. With the quotient and the remainder:

   ```text
   minutes := 200
   fmt.Println(minutes/60, "h", minutes%60, "min")
   ```

4. `float64(7+8+8) / 3` gives `7.666666666666667`. With `(7+8+8)/3` you'd get 7. There's no need to convert the 3: it's a constant, and next to a `float64` it acts as a decimal. (If the grades are in variables, `float64(a+b+c) / 3`.)
5. `a` is 4, because $260 - 256 = 4$. `b` is −56, because $200 - 256 = -56$.
6. A coffee is 110 cents:

   ```text
   coffee := 110
   total := coffee * 3
   fmt.Println(total/100, "euros and", total%100, "cents")
   ```

::::{div}
:class: afondo
7. `((2-5)%24 + 24) % 24` gives 21: it was nine at night. Adding 24 doesn't change the time, because it's a full lap, and it makes sure the number isn't negative. The second `%` takes off the extra lap when it wasn't needed.
8. `sum` is 44, which is **less** than `a`. When you add two unsigned numbers, the result can never be less than either of them, unless it has wrapped around. It always works with the `uint` types: if it goes over, the sum is $a + b - 256$, and since $b$ is less than 256, it ends up below $a$. With the `int` types, which have negatives, it doesn't work as it is.
::::
