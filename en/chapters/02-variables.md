---
title: Variables and types
subtitle: The clean bowl
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

You're about to cook and you take a bowl out of the cupboard. Before putting anything in it, you look inside. At home, there's sometimes a bit of yesterday's flour. In the kitchen of a good restaurant, that never happens: **everything that comes out of the cupboard comes out clean**.

And each bowl is for its own thing. The one for sauces is no good for kneading bread.

## The question

What is inside a variable before you give it a value?

## The idea

A **variable** is a bowl: a place in memory for keeping something. It has three things.

- A **name**, to ask for it.
- A **type**, which says what fits in it and how much space it takes up.
- A **value**, which is what is inside.

The name and the type never change. The value changes whenever you like.

And Go always washes its bowls. When a variable is born, all its bytes are zero. What that means for each type is called the **zero value**.

| Type | Holds | Takes up | Its zero value |
|---|---|---|---|
| `int` | whole numbers | 8 bytes | `0` |
| `float64` | numbers with decimals | 8 bytes | `0` |
| `bool` | yes or no: `true` or `false` | 1 byte | `false` |
| `string` | text | 16 bytes | `""`, a string with no letters |

Those are the sizes on a 64-bit computer, like almost all of them nowadays. The 16 bytes of a `string` are always 16, whether the text is long or short: chapter 7 tells you why.

:::{important} In Go there are no dirty bowls
A variable that hasn't been used yet doesn't hold anything strange. It holds the zero value of its type.
:::

## Building it

### 1 · A bowl fresh from the cupboard

With `var`, the name and the type, in that order, a variable is born.

:::{tip} Predict
This program doesn't give any variable a value. What will it print?
:::

```go
package main

import "fmt"

func main() {
	var diners int
	var price float64
	var open bool
	var dish string
	fmt.Println(diners, price, open, dish)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-1.json","config":{"etiqueta":"var","idea":"Look at the bytes of each variable when it is born: below its value, in the boxes.","titulo":"Four clean bowls"}}
```

All the bytes are `00`. In an `int`, that is 0; in a `bool`, `false`; in a `string`, an empty string. That's why the line it prints ends in `false`: after it comes the empty string, which you can't see.

### 2 · Putting something in: `:=` and `=`

You almost always know what you want to keep, and then there is a shorter way. `:=` **creates** the variable and gives it its first value, all at once. There's no need to say the type: Go gets it from the value.

`=`, without the colon, **changes** the value of a variable that already exists.

```go
package main

import "fmt"

func main() {
	diners := 4
	fmt.Println(diners)
	diners = 6
	fmt.Println(diners)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-2.json","config":{"etiqueta":":=","idea":"The first one creates the bowl. The second one changes what is inside. The bowl is the same: look at its address.","titulo":"Creating and changing"}}
```

The address doesn't change: it's the same place in memory, with another number inside.

The colon is used only once, when the variable is created. If you repeat it, Go complains: `no new variables on left side of :=`.

### 3 · What starting at zero is good for

At closing time, the restaurant adds up what it has taken in. To add things up you need a register, and the register starts out empty.

```go
package main

import "fmt"

func main() {
	var register float64
	register = register + 12.5
	register = register + 9
	fmt.Println("In the register:", register)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-3.json","config":{"etiqueta":"zero value","idea":"Nobody has said that the register starts at 0. There's no need to.","titulo":"The register"}}
```

Line 7 is read from right to left: it works out `register + 12.5` and stores the result in `register`. For the first addition, Go had already put the 0 there.

Notice that `=` is not the equals sign from math. There, $x = x + 12.5$ has no solution. Here it's an order: “store in `register` what was there plus 12.5”.

### 4 · Three sevens

The type isn't a minor detail. Here there are three sevens: an integer, a number with decimals and a string.

:::{tip} Predict
Will all three be stored the same way in memory?
:::

```go
package main

import "fmt"

func main() {
	table := 7
	price := 7.0
	sign := "7"
	fmt.Println(table, price, sign)
	fmt.Printf("%T %T %T\n", table, price, sign)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-4.json","config":{"etiqueta":"types","idea":"Line 9 prints the values. Line 10 prints their types.","titulo":"Three different sevens"}}
```

Line 9 prints `7 7 7`. In the terminal they look the same, and in memory they're nothing alike: look at their bytes.

The type is what tells Go how to read them. To ask Go for the type, there's `fmt.Printf` with `%T`: it prints a string and replaces each `%T` with a type. The `\n` at the end is the line break, which `Printf` doesn't add on its own.

### 5 · Each thing in its bowl

Four diners, at 12.5 euros each.

```go
package main

import "fmt"

func main() {
	diners := 4
	price := 12.5
	fmt.Println("Total:", diners*price)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-5.json","config":{"etiqueta":"does not compile","idea":"An int times a float64. On a calculator it gives 50.","titulo":"Two bowls that don't mix","traduce":{"invalid operation: diners * price (mismatched types int and float64)":"you can't multiply `diners` by `price`, because one is an `int` and the other a `float64`"}}}
```

`mismatched types int and float64`: the types don't match. Go could turn the 4 into 4.0 on its own, as other languages do. It would rather you said so yourself:

```text
fmt.Println("Total:", float64(diners)*price)
```

`float64(diners)` makes a number with decimals that has the same value, and the result is 50. The variable `diners` is still an `int`. These conversions, and what can get lost in them, are what chapter 3 is about.

You can't switch types halfway through either. If `diners` was born with a 4, `diners = "four"` doesn't compile: only integers fit in that bowl.

### 6 · Swapping two bowls at once

Ana is in the kitchen and Luis is in the dining room, and they want to trade places. With two full bowls you'd need a third one, empty, to make the swap. Not in Go: you can give several variables a value all at once.

```go
package main

import "fmt"

func main() {
	kitchen, dining := "Ana", "Luis"
	kitchen, dining = dining, kitchen
	fmt.Println("Kitchen:", kitchen)
	fmt.Println("Dining room:", dining)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-6.json","config":{"etiqueta":"two at once","idea":"Line 7 changes both variables in a single step.","titulo":"The shift change"}}
```

Go first looks at everything on the right, and only then hands it out. That's why neither of the two values is lost.

### 7 · What doesn't change, and what is left over

There are values that must not change: the days of the week, the number of tables in the place. That's what **constants** are for, and you create them with `const`.

```go
package main

import "fmt"

func main() {
	const tables = 10
	tables = 12
	fmt.Println(tables)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-7.json","config":{"etiqueta":"does not compile","idea":"A constant isn't a bowl: it's a label stuck to a number.","titulo":"One table too many","traduce":{"cannot assign to tables (neither addressable nor a map index expression)":"`tables` can't be given another value, because it's a constant"}}}
```

The message, `cannot assign to tables`, is clear up to the parenthesis. What is inside it amounts to this: `tables` has no place in memory where the 12 could be stored. At compile time, wherever the program says `tables`, Go writes a 10.

And there's still the rule of the counter, the one from chapter 1. A variable that nobody uses won't let you compile: `declared and not used`. Watch out for this: giving it a value **is not using it**. Using it means reading it, as when you print it or do some math with it.

::::{div}
:class: afondo
### 8 · Two variables with the same name

Braces mark a **block**, and a variable lives until the block it was born in closes. If inside a block you use `:=` with a name that already existed outside, you don't change the one outside. You create another one that **shadows** it, that is, hides it.

:::{tip} Predict
Which two numbers does it print?
:::

```go
package main

import "fmt"

func main() {
	total := 10
	{
		total := 5
		total = total + 1
		fmt.Println("inside:", total)
	}
	fmt.Println("outside:", total)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/02-variables-8.json","config":{"etiqueta":"blocks","idea":"Two variables, two addresses, a single name.","titulo":"The bowl that hides another one"}}
```

Inside, it's 6; outside, it's still 10: the outer variable hasn't noticed a thing. It's one of the most common slips in Go: you meant to type `=` and you typed `:=`.

### 9 · Untyped constants

Chapter 1 left a loose end: why does `7 / 2.0` compile, if an integer and a decimal don't mix?

Because a number written as it is, like the `7`, doesn't have a type yet. It's an **untyped constant**: just a number, which takes whatever type is needed in each place. Next to `2.0` it acts as a decimal, and the result is 3.5. When you store it in a variable with `:=`, the type is settled.

And as long as it has no type, it has almost no limit. `const huge = 1 << 100` is $2^{100}$, a number with 31 digits that doesn't fit in any `int`. It compiles, and you can do math with it, as long as what ends up in a variable is reasonable.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Creating a variable | `n := 4` | `n = 4` | `let n = 4;` |
| Changing its value | `n = 6` | `n = 6` | Only if it was created with `let mut` |
| Creating it without a value | `var n int`, and it's 0 | You can't | `let n: i32;`, and it won't let you read it |
| Storing a string in it later | It doesn't compile | You can | It doesn't compile |
| An integer times a decimal | It doesn't compile | `4 * 12.5` gives 50.0 | It doesn't compile |

Checked with Go 1.27, Python 3.13 and Rust 1.97. Three answers to the same question: Go gives you a clean bowl, Rust won't let you use it until you fill it, and in Python there is no bowl until there is something to put in it.
:::

## Connections

- **Math.** 0 is the **identity element** of addition: adding it changes nothing. The empty string is the identity for joining strings, and `false` is the one for “or”. That's why you can start adding things up from the zero value without preparing anything.
- **Security.** In C, an unwashed bowl holds what the last person left in it, and it can be something nobody was meant to see. According to [Microsoft](https://www.microsoft.com/en-us/msrc/blog/2020/05/solving-uninitialized-stack-memory-on-windows), that was the cause of 5 to 10% of the security flaws it published in 2017 and 2018. Its remedy was to have the compiler wash many of those variables on its own.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/variables","texto":"Every value takes up bytes, and here nobody washes the bowls: a variable without a value holds whatever was there before."},
{"libro":"python","ruta":"/chapters/variables-assignment","texto":"Here there are no bowls, only labels: the same name can be stuck to a number today and to a string tomorrow."},
{"libro":"rust","ruta":"/capitulos/variables","texto":"A variable that, unless you say otherwise, can't vary."},
{"libro":"cpp","texto":"It inherits C's bowls, and adds `constexpr`: calculations done before the program runs."},
{"libro":"haskell","ruta":"/capitulos/nombres","texto":"Nothing varies here: there isn't even an `=` that changes a value."}
]}
```

## What is still missing

An `int` takes up 8 bytes, and not one more. And with 8 bytes you can't write just any number, the same way a bowl can't hold just any amount of soup. What happens when a number doesn't fit? Does Go complain, or does the bowl overflow?

## Exercises

1. **Three clean bowls.** What does this piece of code print? Count the spaces carefully.

   ```text
   var a int
   var b string
   var c bool
   fmt.Println(a, b, c)
   ```

2. **With a colon or without?** Write `:=` or `=` in each blank:

   ```text
   price ___ 10
   price ___ 12
   dish ___ "soup"
   fmt.Println(price, dish)
   ```

3. **Which type?** Give the type of each value: `7`, `7.0`, `"7"`, `7 > 5`. Check it with `%T`.

4. **The wheel.** If `a`, `b` and `c` are 1, 2 and 3, what are they after `a, b, c = b, c, a`?

5. **The mechanic.** This program has two errors. Find them before you compile it, and fix them. It should print 50.

   ```text
   tables := 4
   price := 12.5
   tip := 2
   total := tables * price
   fmt.Println(total)
   ```

6. **Three bills.** Write a program that adds up three bills, of 12, 30 and 8 euros, in a variable that starts at its zero value, and that prints the total.

::::{div}
:class: afondo
7. **Which of the two?** What does this piece of code print? What if you change the second `:=` to `=`?

   ```text
   table := 1
   {
       table := 2
       table = table * 10
   }
   fmt.Println(table)
   ```

8. **A decimal that vanishes.** With `const n = 7` and `m := 7`, what does `fmt.Println(n/2.0, m/2.0)` print? And why doesn't `m/2.5` even compile?
::::

## Answers

1. `0`, two spaces and `false`. Between the two spaces is the empty string: `Println` puts a space between every two things, even if you can't see one of them.
2. `:=`, `=` and `:=`. The first and the third create; the second changes.
3. `int`, `float64`, `string` and `bool`.
4. 2, 3 and 1. Go first looks at the three values on the right, and then hands them out.
5. `tip` is left over, since nobody uses it, and you can't multiply an `int` by a `float64`. Fixed:

   ```text
   tables := 4
   price := 12.5
   total := float64(tables) * price
   fmt.Println(total)
   ```

6. It prints `50`:

   ```text
   var total int
   total = total + 12
   total = total + 30
   total = total + 8
   fmt.Println(total)
   ```

::::{div}
:class: afondo
7. It prints 1: the one inside is another variable, which is 20 and disappears when the brace closes. With `=`, there is a single variable inside and outside, and it prints 20.
8. `3.5 3`. `n` is an untyped constant, and next to `2.0` it acts as a decimal. `m` is already an `int`, so it's `2.0` that adapts: since it's exactly 2, it acts as an integer, and dividing integers gives 3. With `2.5` it can't, because it would lose the half: `2.5 (untyped float constant) truncated to int`.
::::
