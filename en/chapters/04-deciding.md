---
title: Deciding and repeating
subtitle: Look first, and look again
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

Watch the person at the door of a restaurant. When people arrive, that person asks: “Do you have a reservation?” If they do, they go to their table. If they don't, but there's room, they get a table too. And if there isn't any room, they wait.

Now watch the person who takes the orders. They go to table 1 and take the order; they go to 2 and take the order; they go to 3… It's always the same thing, with a different table each time, until there are none left.

With those two things, **choosing** and **repeating**, you can run a restaurant. And you can write any program.

## The question

How does a program know which lines to run, and how many times?

## The idea

By asking itself a yes-or-no question. That question is called a **condition**, and its answer is a `bool`: `true` or `false`.

- `if` looks at the condition **once**. If it's true, it runs its block.
- `for` looks at it **again and again**. As long as it's true, it repeats its block.

The **block** is what goes between the braces.

:::{important} One `if` and one `for`
In other languages there are several ways of repeating: `while`, `do`, `foreach`… Go has a single word, `for`, and it works for everything.
:::

To ask questions you need comparisons:

| You write | It asks |
|---|---|
| `a == b` | are they equal? |
| `a != b` | are they different? |
| `a < b`, `a <= b` | is it less than? is it less than or equal to? |
| `a > b`, `a >= b` | is it greater than? is it greater than or equal to? |

And you can combine them: `&&` is “and”, `||` is “or” and `!` is “not”.

## Building it

### 1 · Looking first

This is the program that crashed in chapter 3, the one for the Sunday without tables. Now it looks before dividing.

:::{tip} Predict
Which lines are not going to run?
:::

```go
package main

import "fmt"

func main() {
	sales := 100
	tables := 0
	if tables > 0 {
		fmt.Println("Per table:", sales/tables)
	} else {
		fmt.Println("Nobody came")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-1.json","config":{"etiqueta":"if","idea":"else means “if not”. Of the two blocks, one always runs, and only one.","titulo":"The Sunday, fixed"}}
```

The arrow skips line 9. The division by zero is still written in the program, but nobody ever gets to do it.

The condition has no parentheses, and the braces are required, even if there's only one line inside. The `else` goes on the same line as the closing brace, because of what you saw in chapter 1: if you move it down, Go puts a semicolon where it shouldn't.

### 2 · More than two paths

With `else if` you chain questions together. The block that runs is the one for **the first** condition that is true.

```go
package main

import "fmt"

func main() {
	people := 2
	if people <= 2 {
		fmt.Println("To the bar")
	} else if people <= 6 {
		fmt.Println("To a table")
	} else {
		fmt.Println("To the back room")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-2.json","config":{"etiqueta":"else if","idea":"Two people is also fewer than six. Does it matter?","titulo":"At the door"}}
```

Both conditions are true, because 2 is less than or equal to 2 and also to 6. But as soon as one is true, the rest aren't even looked at. That's why **order matters**.

### 3 · Asking is not storing

An everyday slip: typing one equals sign where there should have been two.

```go
package main

import "fmt"

func main() {
	tables := 4
	if tables = 0 {
		fmt.Println("Nobody came")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-3.json","config":{"etiqueta":"does not compile","idea":"With one equals sign you store a value. With two, you ask.","titulo":"One equals sign too few","traduce":{"syntax error: cannot use assignment tables = 0 as value":"`tables = 0` stores a 0, and that isn't a question"}}}
```

In C, this same slip compiles: it stores the 0 and keeps going as if nothing had happened. In Go, the condition of an `if` has to be a `bool`, and nothing else will do. Not even `if tables`, on its own.

### 4 · The menu for each day

When all the questions are about the same thing, a `switch` makes it clearer. You read it as “depending on the day”.

```go
package main

import "fmt"

func main() {
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday: closed")
	case 2, 3, 4:
		fmt.Println("Set menu")
	default:
		fmt.Println("Full menu")
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-4.json","config":{"etiqueta":"switch","idea":"Each case is a value, or several separated by commas. default is “in any other case”.","titulo":"Depending on the day"}}
```

The `switch` tries its cases from top to bottom and, when one matches, it runs that one and finishes. In C and in other languages you have to remember to say “and stop here” at the end of each case. In Go there's no need.

### 5 · From table to table

Now, on to repeating. The best-known `for` has three parts, separated by semicolons:

```text
for table := 1; table <= 3; table++ {
```

1. `table := 1`, **how it starts**. It's done only once.
2. `table <= 3`, **the condition**. It's looked at before each pass.
3. `table++`, **the step**. It's done at the end of each pass.

```go
package main

import "fmt"

func main() {
	for table := 1; table <= 3; table++ {
		fmt.Println("Table", table)
	}
	fmt.Println("That's all of them")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-5.json","config":{"etiqueta":"for","idea":"Notice when table changes: on the way back to line 6.","titulo":"Taking orders"}}
```

The variable `table` is born with the loop and disappears with it: on line 9 it no longer exists.

There's a shortcut for counting. `for table := range 5` makes five passes, with `table` equal to 0, 1, 2, 3 and 4. It starts at 0 and **never gets to 5**.

### 6 · While there is some left

Often you don't know how many passes it will take. There are 10 servings of soup left, and each table orders 3. How many tables can be served?

If you keep only the middle one of the three parts of the `for`, you get a “while”:

```go
package main

import "fmt"

func main() {
	servings := 10
	tables := 0
	for servings >= 3 {
		servings -= 3
		tables++
	}
	fmt.Println(tables, "tables; left over:", servings)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-6.json","config":{"etiqueta":"while","idea":"“While there are 3 or more servings left”. The condition is looked at before each pass.","titulo":"The pot of soup"}}
```

Three tables, and one serving left over. Does that ring a bell? Those are `10 / 3` and `10 % 3`. Dividing means subtracting many times.

:::{warning} The loop that never ends
If you forget the line `servings -= 3`, the condition is always true and the program never finishes. In the terminal you stop it with **Ctrl + C**.
:::

### 7 · Leaving halfway through

A `for` with nothing after it, `for {`, goes around forever. To get out of it there's `break`. Here the orders double every time, 32, 64…, in a `uint8`, which as you know only goes up to 255.

:::{tip} Predict
Will it ever end?
:::

```go
package main

import "fmt"

func main() {
	var orders uint8 = 16
	for {
		orders *= 2
		if orders == 0 {
			break
		}
		fmt.Println(orders)
	}
	fmt.Println("It has wrapped around")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-7.json","config":{"etiqueta":"break","idea":"The question isn't at the start of the loop, but in the middle.","titulo":"Doubling until it bursts"}}
```

After 128 would come 256, which doesn't fit, and the byte ends up at 0.

`break` leaves the loop. Its sibling `continue` doesn't leave: it cuts the pass short and goes on to the next one. It's useful for skipping cases, as in “if the table is empty, `continue`”.

### 8 · The oldest loop in the world

You have 48 croquetas and 36 empanadillas (small fried turnovers), and you want to make as many identical trays as possible, with nothing left over. You have to find the largest number that divides them both: their **greatest common divisor**.

Euclid solved it about 2300 years ago, with a loop. Divide the big one by the small one, and keep the small one and the remainder. Repeat until the remainder is 0.

```go
package main

import "fmt"

func main() {
	a, b := 48, 36
	for b != 0 {
		a, b = b, a%b
	}
	fmt.Println("Trays:", a)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/04-decidir-8.json","config":{"etiqueta":"Euclid","idea":"Everything you've learned, in three lines: changing two variables at once, the remainder and a loop.","titulo":"The greatest common divisor"}}
```

Twelve trays, each with 4 croquetas and 3 empanadillas.

Why does it work? Whatever divides 48 and 36 also divides what is left when you take 36 away from 48, which is 12. So the problem “48 and 36” has the same answer as “36 and 12”, which is smaller.

Euclid did it by subtracting, over and over. With the remainder you save many passes: you've already seen that dividing means subtracting.

::::{div}
:class: afondo
### 9 · Details for professionals

**A variable for the `if`.** You can create a variable that only lives inside the `if` and its `else`. It goes first, with a semicolon:

```text
if remainder := 17 % 5; remainder != 0 {
    fmt.Println("Left over:", remainder)
}
```

You'll see it all the time from chapter 12 on, with errors.

**A `switch` with nothing after it.** `switch {`, on its own, is a tidier way to write a chain of `else if`: each `case` has its own condition.

**Leaving two loops at once.** `break` only leaves the loop it's in. To leave the outer one too, you give it a name:

```text
outer:
    for i := range 3 {
        for j := range 3 {
            if i*j == 2 {
                break outer
            }
        }
    }
```

And a warning: inside a `switch`, `break` leaves the `switch`, not the loop around it. To leave the loop, you need the name too.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Choosing | `if a > 0 {` | `if a > 0:` | `if a > 0 {` |
| Repeating while | `for a > 0 {` | `while a > 0:` | `while a > 0 {` |
| Counting from 0 to 4 | `for i := range 5 {` | `for i in range(5):` | `for i in 0..5 {` |
| Forever | `for {` | `while True:` | `loop {` |
| `if a = 5` | It doesn't compile | It doesn't compile | It doesn't compile |
| A value between two others | `1 < a && a < 10` | `1 < a < 10` | `1 < a && a < 10` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. Python also looks at the whole file before starting, and with `if a = 5` it doesn't even get going. The last row is a gift from Python: it lets you write it the way you would in math class.
:::

## Connections

- **Math.** Euclid's loop is in book VII of his *Elements*. And for some three-line loops, nobody knows whether they always end: the one in exercise 6 has gone decades without an answer.
- **Security.** In 2014 it was discovered that iPhones and Macs weren't properly checking who they were talking to when they connected to a secure page. The cause was [a repeated line](https://www.imperialviolet.org/2014/02/22/applebug.html) after an `if` in C without braces: the first one was inside the `if`, and the second one was outside. In Go braces are required, and with them the slip jumps out at you.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/capitulos/decidir","texto":"Here an `if` also has a value: you can store it in a variable."},
{"libro":"c","ruta":"/chapters/deciding-and-repeating","texto":"The `switch` that doesn't stop on its own, and the `=` that compiles where a `==` should have been."},
{"libro":"haskell","ruta":"/capitulos/decidir","texto":"A language without loops: to repeat, a function calls itself."},
{"libro":"python","ruta":"/chapters/loops","texto":"The same loops, with indentation instead of braces."}
]}
```

## What is still missing

Euclid's loop works with 48 and 36. What if you now want the greatest common divisor of 100 and 75? What about ten more pairs? You're not going to copy the three lines every time. You need to give them a **name**, and to be able to say: “do that Euclid thing, now with these two”.

## Exercises

1. **Even or odd.** Write a program that, starting from `n := 7`, says whether it's even or odd. Hint: the remainder.

2. **How many passes?** Say how many passes each loop makes:

   ```text
   (a) for i := 0; i < 5; i++ {
   (b) for i := 0; i <= 5; i++ {
   (c) for i := range 5 {
   (d) for i := 10; i > 0; i -= 3 {
   (e) for i := 5; i < 5; i++ {
   ```

3. **Order matters.** In the program at the door, someone changes the order and asks `people <= 6` first. Which people are sent to the wrong place, and where do they end up?

4. **The times table.** Print the 7 times table, from 1 to 10, with lines like `7 x 3 = 21`.

5. **Gauss.** Add up the numbers from 1 to 100 with a loop. (Gauss, they say, only needed $\tfrac{100 \cdot 101}{2}$.)

6. **The loop nobody understands.** Start with a number. If it's even, divide it by 2. If it's odd, multiply it by 3 and add 1. Repeat until you get to 1. Write the program and try it with 6.

::::{div}
:class: afondo
7. **Count to 255.** Someone wants to print all the numbers that fit in a `uint8`, and writes this. It compiles. What happens when it runs?

   ```text
   for i := uint8(0); i <= 255; i++ {
       fmt.Println(i)
   }
   ```

8. **FizzBuzz.** For the numbers from 1 to 15, print `Fizz` if it's a multiple of 3, `Buzz` if it's a multiple of 5, `FizzBuzz` if it's a multiple of both, and the number in all other cases. Do it with a `switch` with nothing after it.
::::

## Answers

1. If the remainder of dividing by 2 is 0, it's even:

   ```text
   n := 7
   if n%2 == 0 {
       fmt.Println("even")
   } else {
       fmt.Println("odd")
   }
   ```

2. (a) 5. (b) 6, because it includes 5. (c) 5. (d) 4: 10, 7, 4 and 1. (e) None: the condition is looked at before the first pass.
3. Those who come alone or in pairs end up at a table, because 1 and 2 are also less than or equal to 6. The question about the bar never gets asked.
4. A loop from 1 to 10:

   ```text
   for i := 1; i <= 10; i++ {
       fmt.Println("7 x", i, "=", 7*i)
   }
   ```

5. It gives 5050:

   ```text
   sum := 0
   for i := 1; i <= 100; i++ {
       sum += i
   }
   fmt.Println(sum)
   ```

6. With 6 you get 6, 3, 10, 5, 16, 8, 4, 2 and 1:

   ```text
   n := 6
   for n != 1 {
       fmt.Println(n)
       if n%2 == 0 {
           n /= 2
       } else {
           n = 3*n + 1
       }
   }
   fmt.Println(n)
   ```

   It's called the **Collatz conjecture**. Try it with 27: it takes 111 steps before it gets to 1.

::::{div}
:class: afondo
7. It never ends. A `uint8` is always less than or equal to 255, so the condition is always true: after 255 comes 0. You fix it by counting with an `int`.
8. First you have to ask about the multiple of both, because order matters:

   ```text
   for n := 1; n <= 15; n++ {
       switch {
       case n%15 == 0:
           fmt.Println("FizzBuzz")
       case n%3 == 0:
           fmt.Println("Fizz")
       case n%5 == 0:
           fmt.Println("Buzz")
       default:
           fmt.Println(n)
       }
   }
   ```
::::
