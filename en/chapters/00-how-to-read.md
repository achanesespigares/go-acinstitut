---
title: How to read this book
---

Every chapter follows the same path, the one used in the genetic-constructive method:

1. An everyday **starting point**.
2. The **question** that generalizes it.
3. The minimal **idea** that holds it up.
4. **Building it**, with code.
5. The **connections** with other topics.
6. **What is still missing**: something the chapter leaves open, which leads to the next one.

## The two routes

What isn't essential goes in sections marked **In depth**, with a black label and a line down the left side. If you follow the core route, you can hide them with the switch at the start of each chapter. That way, what you read never skips a step.

```{anywidget} ../widgets/rutas.mjs
{}
```

:::{div}
:class: afondo
This is an “In depth” section. If you choose the core route, it disappears from the page.
:::

## The viewers

Below the key programs there is a viewer. This is how you use it:

- **Step ▶** moves forward one line; **◀** goes back; **Play** moves forward on its own.
- In the **program**, the arrow marks the line that is about to run. It hasn't run yet: what you see in memory is what is there just before.
- **Memory** shows the **stack**: one **frame** for each function that is running, with its variables. Each variable shows its **type**, its **value**, its **address** and its **bytes**.
- The **terminal** shows what you'll see on your own computer: the command that starts the program, what Go says and what the program prints.
- Below memory, a sentence tells you what has changed at each step.

### Several things at once

When a program has several tasks going, each one gets its own lane: green if it's working, ochre if it's waiting and gray if it's ready and waiting for its turn. And in the bar at the top there is a clock.

Here is a preview of Part IV. `kitchen` prepares three dishes, and each one takes it a second. `main`, which is the dining room, serves them as they come. You don't need to understand the program: watch how the two of them wait for each other.

```go
package main

import (
	"fmt"
	"time"
)

func kitchen(dishes chan string) {
	for _, p := range []string{"soup", "pasta", "fruit"} {
		time.Sleep(time.Second)
		dishes <- p
	}
	close(dishes)
}

func main() {
	dishes := make(chan string)
	go kitchen(dishes)
	for p := range dishes {
		fmt.Println("serving", p)
	}
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/00-como-leer-1.json","config":{"etiqueta":"preview","idea":"Two goroutines and a channel, which is the pass: the little window where the kitchen hands over the dishes. Move forward with the Step button.","titulo":"The kitchen and the dining room"}}
```

### When the program doesn't compile

If the program has an error, Go doesn't start it. The viewer then shows you what the compiler has seen, and on which line.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello, world")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/00-como-leer-2.json","config":{"etiqueta":"does not compile","idea":"The program asks for a tool, os, and then doesn't use it. Go won't let that through.","titulo":"What the compiler sees"}}
```

## Trying out your own code

There are three ways, and all three use the real Go:

- **In this book's [lab](lab.md)**: you write your program and see it from the inside, with its goroutines, in the same viewer as the chapters. Go is downloaded to your browser and everything happens there.
- **In the browser, with nothing to install**: the [Go Playground](https://go.dev/play/), the official page for trying out Go. You need a connection: the program runs on its server.
- **On your own computer**: install Go from [go.dev](https://go.dev/doc/install).

## Checked with the real Go

All the code in the book has been run with **Go 1.27** on Linux, on an x86-64 processor. Every time the original Spanish edition changes, GitHub does it all again. Delve, the Go debugger, stops each program at every line and copies what each goroutine is doing, its variables and what it has printed. The viewers don't work anything out: they only tell you what Delve has seen. The addresses are the ones from that run. On your computer they'll be different, but the story is the same.

:::{div}
:class: afondo
A technical detail. When several goroutines work at once, the exact order can change from one run to the next. So that the viewer always tells the same story, here the programs run with a single processor, with a simulated clock (the same one the Go Playground uses: waiting a second doesn't cost a second) and with Go's randomness fixed. What you see is a real run, one of the possible ones. In Part IV you'll see what happens with the others.
:::

## The same idea in three languages

Some chapters have a box with the same problem solved in Go, in Python and in Rust. Python is the most comfortable one to write; Rust is the one that checks the most before starting. Go sits in the middle on purpose: little to learn, and fast.

## The same thread in other books

This book is part of a collection, and many ideas travel from one language to another. At the end of each chapter, a few cards take you to the same thread in another book. The ones marked “(in Spanish)” haven't been translated yet.
