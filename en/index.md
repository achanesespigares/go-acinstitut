---
title: Mirar y ver · Go
subtitle: how your code thinks
---

A book for learning Go by watching how each program thinks: line by line, with its memory in view and **with everything it does at once laid out side by side, lane by lane**. (*Mirar y ver* is Spanish for “to look and to see”.) It is part of a collection, with the books on [Python](https://python.antonychanes.com/en/), [R](https://r.antonychanes.com/en/), [Julia](https://julia.antonychanes.com/en/), SageMath, Lean 4, MATLAB, [SQL](https://sql.antonychanes.com/en/), [C](https://c.antonychanes.com/en/), Rust and Haskell, and it is made with the same method. Each idea starts from an everyday situation, is built with code and is checked by watching it run.

Think of a restaurant on a Saturday night. The kitchen is making three dishes while the waiters take orders at two tables, and somebody is scrubbing the pots. Nobody waits for anybody else to finish before starting on their own work. And yet the dishes get to their table, because there's a place where they all meet: the pass, the window between the kitchen and the dining room.

Go was invented for programming like that. A program can have many tasks running, which in Go are called **goroutines**, and they pass things to each other through a pass called a **channel**. It takes very little writing: to start a task, you put the word `go` in front of it. The hard part is picturing what is going on, because several things are going on at once. In this book you can see it.

The whole book uses **Go 1.27**. You don't need to know how to program in any other language.

## One book, two routes

Like the IB programs, with their standard level and their higher level, this book has **two routes** that live side by side on the same pages.

- The **core route** is the one everyone follows: the idea with a worked example, the program shown line by line and the exercises. It works for class and for learning on your own.
- The **In depth** sections carry a black label. They tell you what Go does internally and how professionals work with it. You can skip them without losing the thread.

Choose your route here. The whole book remembers your choice, and you can change it whenever you like from any chapter.

```{anywidget} ./widgets/rutas.mjs
{}
```

## What is in it

The book is complete: twenty-seven chapters. Twenty-five come in five parts, and the last two are projects. Start with [How to read this book](chapters/00-how-to-read.md). And to see your own programs from the inside, there's the [lab](chapters/lab.md). The whole table of contents:

| Part | Chapters |
|---|---|
| I · First steps | [Compiling and running](chapters/01-compiling.md): `go run` and `go build` · [Variables and types](chapters/02-variables.md): `:=` and the zero value · [Numbers and conversions](chapters/03-numbers.md): when they don't fit · [Deciding and repeating](chapters/04-deciding.md): a single `for` · [Functions](chapters/05-functions.md): several results and `defer` |
| II · Data in memory | [Slices](chapters/06-slices.md): a window onto an array · [Strings](chapters/07-strings.md): `string`, bytes and `rune` · [Maps](chapters/08-maps.md) · [Pointers](chapters/09-pointers.md), and where each piece of data goes · [`struct` and methods](chapters/10-structs.md) |
| III · Giving the program its shape | [Interfaces](chapters/11-interfaces.md): what it can do · [Errors](chapters/12-errors.md): `if err != nil` · [Closures and iterators](chapters/13-closures.md) · [Generics](chapters/14-generics.md) |
| IV · Several things at once | [Goroutines](chapters/15-goroutines.md): start it, then wait · [Channels](chapters/16-channels.md): hand to hand · [`select`](chapters/17-select.md): waiting for several · [Sharing without colliding](chapters/18-races.md): races and `Mutex` · [When it gets stuck](chapters/19-context.md): deadlocks and `context` · [Patterns](chapters/20-patterns.md): splitting up the work |
| V · On the inside, and like a professional | [The scheduler](chapters/21-scheduler.md) · [The garbage collector](chapters/22-garbage-collector.md) · [Packages and modules](chapters/23-packages.md) · [Testing](chapters/24-testing.md): `go test` · [Performance](chapters/25-measuring.md): measuring |
| Projects | [Counting words, with goroutines](chapters/26-words.md) · [A live chat](chapters/27-chat.md) |

:::{note} How to cite this book
Chanes Espigares, A. (2026). *Mirar y ver · Go · cómo piensa tu código* (version 0.1.0). AC Institut. [https://doi.org/10.5281/zenodo.25641612](https://zenodo.org/records/25641612)

That reference is for the original Spanish edition; you're reading its English translation. The version cited is stored on Zenodo and doesn't change. To recommend the book, use [https://doi.org/10.5281/zenodo.25641611](https://zenodo.org/records/25641611), which always leads to the latest one.
:::

:::{note} License
Text, diagrams and design: [CC BY-NC-ND 4.0](https://creativecommons.org/licenses/by-nc-nd/4.0/deed.en) © Antonio Chanes Espigares. In addition, the example programs in the book may be freely copied, changed and shared for learning or teaching.
:::
