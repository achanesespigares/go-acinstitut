---
title: Pointers
subtitle: And where each piece of data goes
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

A dish leaves the kitchen and the head chef doesn't give the waiter a copy of the table: she says “**for table seven**”. With that number, the waiter goes to the real table, and what they leave there is what the person sitting at it finds.

And in the kitchen, each cook works on their own stretch of **counter**, which is wiped clean when the recipe is finished. What has to last longer, a sauce for the whole night, isn't left on the counter: it goes in the **walk-in fridge**, where it stays even if the cook leaves.

## The question

How does a function change a variable that belongs to whoever calls it, if it only gets copies? And where do you keep something that has to outlive the function that created it?

## The idea

Every variable lives at an **address** in memory. A **pointer** is a variable that holds an address: not the dish, but the table number.

| You write | You read it as | What it is |
|---|---|---|
| `&servings` | “the address of `servings`” | an `*int` |
| `p := &servings` | “`p` points to `servings`” | `p` holds that address |
| `*p` | “what's in the place `p` points to” | the `int` in `servings` |
| `var p *int` | a pointer without an address | it's `nil` |

If a function receives a pointer, it receives a copy of the address. But with that copy it gets to the real place.

A program's memory has two parts. The **stack**, which you already know from chapter 5, is the counter: each function's frame is erased when it finishes. The **heap** is the walk-in fridge: what is kept there lasts as long as someone needs it. And in Go you're not the one who decides where each thing goes: the compiler does.

## Building it

### 1 · The address of a variable

```go
package main

import "fmt"

func main() {
	servings := 5
	p := &servings
	*p = 8
	fmt.Println(servings, *p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-1.json","config":{"etiqueta":"&","idea":"The bytes of p are the address of servings, written backward: compare them.","titulo":"For table seven"}}
```

Look at the bytes of `p`: they're the address of `servings`, with the last bytes first, which is how the processor stores numbers. And `*p = 8` doesn't change `p`: it changes what's in the place it points to, which is `servings`.

### 2 · `double`, at last

In chapter 5, `double(servings)` didn't double anything, because it was working with a copy. Now it gets the address.

:::{tip} Predict
How many frames will you see, and in which one does the number change?
:::

```go
package main

import "fmt"

func double(p *int) {
	*p = *p * 2
}

func main() {
	servings := 5
	double(&servings)
	fmt.Println(servings)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-2.json","config":{"etiqueta":"*int","idea":"The 10 appears in main's frame, even though the line doing the work belongs to double.","titulo":"Double, this time for real"}}
```

`double` has its own `p`, a copy. But what is inside it is the address of `servings`, which is in `main`'s frame. That's why you see the change down there, in `main`.

That's how the slices and maps from chapters 6 and 8 were already working, without saying so: they have an address inside.

### 3 · Really swapping

```go
package main

import "fmt"

func swap(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	kitchen, dining := 3, 5
	swap(&kitchen, &dining)
	fmt.Println(kitchen, dining)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-3.json","config":{"etiqueta":"two","idea":"The swap from chapter 2, done from another function.","titulo":"Shift change"}}
```

It's the swap of two at once from chapter 2, but through two addresses. Without pointers, `swap` could only change its own copies.

### 4 · A pointer that doesn't point

:::{tip} Predict
Which line crashes the program?
:::

```go
package main

import "fmt"

func main() {
	var p *int
	fmt.Println(p == nil)
	*p = 1
	fmt.Println(*p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-4.json","config":{"etiqueta":"nil","idea":"The 8 bytes of p, all zero: no address.","titulo":"The table that doesn't exist"}}
```

A pointer without an address is `nil`, the zero value of pointers. Asking whether it's `nil` is fine; but going where it points isn't: there is nowhere to go. Go panics with `invalid memory address or nil pointer dereference`.

If a function receives a pointer that could be `nil`, the first thing to do is ask: `if p == nil { return }`.

### 5 · What outlives its function

:::{tip} Predict
`register` is a variable in `newRegister`. When the function finishes and its frame is erased, where will `p` point?
:::

```go
package main

import "fmt"

func newRegister() *int {
	register := 100
	return &register
}

func main() {
	p := newRegister()
	*p += 20
	fmt.Println(*p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-5.json","config":{"etiqueta":"heap","idea":"Notice the label on register while newRegister is working.","titulo":"The sauce for the whole night"}}
```

In C this would be a serious mistake: returning the address of something that is in a frame about to be erased. Not in Go. The compiler sees that `register` has to outlive its function, and it puts it **on the heap** from the very beginning, not on the stack. That's why the viewer marks it that way, and that's why `p` still points to an `int` that exists, even though it no longer has a name.

That decision is called **escape analysis**, and you can see it. With `go build -gcflags=-m`, the compiler tells you what it has decided. Among other lines, you get these:

```text
$ go build -gcflags=-m program.go
# command-line-arguments
./program.go:6:2: moved to heap: register
./program.go:13:13: ... argument does not escape
./program.go:13:14: *p escapes to heap
```

The first one is the one that matters: `register` has been moved to the heap. The other two are about what `fmt.Println` receives, and they'll make sense in chapter 11. If a variable doesn't leave its function, it stays on the stack, which is faster: nobody has to come and collect it afterward.

`new(int)` is another way of creating an `int` without a name and keeping its address: `p := new(int)` is the same as `x := 0; p := &x`.

::::{div}
:class: afondo
### 6 · A pointer to a box that moves

:::{tip} Predict
After the `append`, which box does `p` point to?
:::

```go
package main

import "fmt"

func main() {
	sales := []int{120, 95, 80}
	p := &sales[0]
	sales = append(sales, 60)
	*p = 1
	fmt.Println(sales[0], *p)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-6.json","config":{"etiqueta":"append","idea":"Before the append, p points to sales[0]. And afterward?","titulo":"The ticket on the old rail"}}
```

`p` pointed to box 0 of the array. But the 60 didn't fit, and `append` moved everything to a new array (chapter 6). `p` still points to the old one, which is no longer the one `sales` has. It prints `120 1`. Keeping the address of a box in a slice that can grow is asking for trouble.

### 7 · No math with addresses

In C, you can add 1 to a pointer to go to the next box. Not in Go:

```go
package main

import "fmt"

func main() {
	x := 5
	p := &x
	fmt.Println(p + 1)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/09-punteros-7.json","config":{"etiqueta":"does not compile","idea":"An address isn't a number you can do math with.","titulo":"The table next door","traduce":{"invalid operation: p + 1 (mismatched types *int and untyped int)":"you can't add 1 to a pointer: `p` is an `*int`, not a number"}}}
```

That's why a pointer in Go always points to something of its type, or to nothing. For going through boxes there are slices, which check every position. Anyone who really needs to do math with addresses has the `unsafe` package, and its name says it all.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| The address of `x` | `&x` | there isn't one | `&x` or `&mut x` |
| Changing something through it | `*p = 8` | not with a number | `*p = 8`, with `&mut` |
| An empty pointer | `nil`, and a panic when you use it | there isn't one | it doesn't exist: you use `Option` |
| Math with addresses | no | no | only inside `unsafe` |
| Who decides stack or heap | the compiler | everything goes on the heap | the programmer, with `Box` |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Python, every variable is already a name that points to an object, but there's no way to point to the variable itself.
:::

## Connections

- **History.** `nil` has a father, and he regretted it. In 1965, while designing the language ALGOL W, Tony Hoare added the null reference because it was so easy to implement. In a talk in 2009 he called it [his billion-dollar mistake](https://www.infoq.com/presentations/Null-References-The-Billion-Dollar-Mistake-Tony-Hoare/), because of all the failures it has caused. Go keeps `nil`; Rust, as you saw in the table, doesn't have it in safe code.
- **Math.** With pointers, some pieces of data point to others, and what you get is a **graph**: points joined by arrows. Lists, trees and networks are graphs made of pointers. The garbage collector in chapter 22 goes through that graph starting from the live variables, and whatever can't be reached by following arrows is thrown away.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/pointers","texto":"Pointers you can do math with, and the address of something that has already been erased."},
{"libro":"rust","ruta":"/chapters/borrowing","texto":"Borrowing instead of pointing: the compiler makes sure the address is still good."},
{"libro":"python","ruta":"/chapters/variables-assignment","texto":"Names that point to objects, without & or *."}
]}
```

## What is still missing

For each dish you want to keep its name, its price and whether it has gluten. With what you know, that would be one map for each thing, or three slices that have to be kept in the same order. And a function that changes the price of a dish would need to receive… what, exactly? You need a **card** with several things on it, which travels as one piece, and which you can pass whole, with just its address.

## Exercises

1. **Swapping.** Without looking at section 3, write `func swap(a, b *int)` and try it with 1 and 2.

2. **Predict.** What does it print?

   ```text
   z := 1
   p := &z
   q := p
   *q = 5
   fmt.Println(z)
   ```

3. **Changing the arrow.** What does it print? Why doesn't `w` change?

   ```text
   func change(p *int) {
       other := 99
       p = &other
   }

   func main() {
       w := 3
       change(&w)
       fmt.Println(w)
   }
   ```

4. **Counter.** Write `func addOne(n *int)` and call it three times on a variable that starts at 0.

5. **Does it compile?** What happens with `p := &5`?

6. **Careful.** Write a `func increment(p *int)` that doesn't crash if it receives `nil`.

::::{div}
:class: afondo
7. **To the heap?** Of these two functions, which one makes its variable go to the heap? Check it with `go build -gcflags=-m`.

   ```text
   func newTables() *int {
       tables := 12
       return &tables
   }

   func sum() int {
       register := 2
       p := &register
       return *p + 1
   }
   ```

8. **With `new`.** What does it print?

   ```text
   r := new(int)
   *r += 3
   fmt.Println(*r)
   ```
::::

## Answers

1. As in section 3:

   ```text
   func swap(a, b *int) {
       *a, *b = *b, *a
   }
   ```

   With `x, y := 1, 2` and `swap(&x, &y)`, they end up as `2 1`.

2. `5`. `p` and `q` hold the same address, the address of `z`.
3. `3`. `change` receives a copy of the address and changes that copy so that it points to `other`. It never touches `w`. To change `w` you'd have to write `*p = 99`.
4. It ends at 3:

   ```text
   func addOne(n *int) {
       *n++
   }
   ```

5. It doesn't compile: `cannot take address of 5`. A 5 written like that doesn't live anywhere. You have to store it in a variable first or, since Go 1.26, ask for `new(5)`, which creates an `int` with that value.
6. You ask first:

   ```text
   func increment(p *int) {
       if p == nil {
           return
       }
       *p++
   }
   ```

::::{div}
:class: afondo
7. Only `tables`, which outlives `newTables`: the compiler says `moved to heap: tables`. `register` doesn't leave `sum`, and it stays on the stack even though its address is taken.
8. `3`. `new(int)` creates an `int` that is 0 and gives you its address.
::::
