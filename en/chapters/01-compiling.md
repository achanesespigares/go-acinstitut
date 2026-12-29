---
title: Compiling and running
subtitle: The recipe and the lunch box
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

You want a friend to try your lentils. There are two ways to do it.

You can give her the **recipe**. It weighs nothing and she can change it to her taste, but to eat she needs a kitchen, the ingredients and someone who knows how to follow it.

Or you can give her a **lunch box**. She opens it and eats, wherever she is. She doesn't even need a kitchen.

## The question

What does a program have to carry inside for it to work on a computer where nothing has been prepared?

## The idea

What you write is the recipe: a text file, `program.go`. A computer's processor doesn't understand recipes. It understands **machine code**: very simple instructions, written as numbers. The Go **compiler** reads the whole recipe, cooks it and packs the lunch box: a file with the machine code, which is called an **executable**.

Go gives you both commands:

```text
go run program.go
go build program.go
```

- `go run` **cooks and serves**: it compiles the program, starts it and doesn't keep the lunch box. It's the one you'll use while you learn.
- `go build` **cooks and packs**: it creates the executable, `program`, and leaves it in the folder. To start it you type `./program`; the `./` means “the one in this folder”.

:::{important} Go's lunch box has everything in it
A Go executable carries everything it needs with it. Whoever receives it doesn't have to install anything, not even Go.
:::

## Building it

### 1 · Hello, world

The smallest program that does something you can see has three pieces.

- `package main` says what kind of file it is: a program that can be started. Every Go file belongs to a **package**, and the one for the main program is called `main`.
- `import "fmt"` asks for a ready-made tool. `fmt` is the package that prints text with a **f**or**m**a**t**.
- `func main()` is the **main function**. Every Go program starts there. What it does goes between braces.

Inside, `fmt.Println` prints a line. You read it as “the `Println` function from the `fmt` package”.

:::{tip} Predict
How many of these seven lines are going to run?
:::

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, world")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-1.json","config":{"etiqueta":"Println","idea":"The compiler reads the whole file before starting. Then the program starts at main.","titulo":"Hello, world"}}
```

Only line 6 runs; then the arrow goes to the brace that closes `main`, and that's the end of it. The rest are instructions for the compiler, which has already read them: what this is and what it needs.

In memory there is just one frame, the one for `main`, and it's empty: this program has no variables. It will have some in chapter 2.

### 2 · Printing numbers

You can give `fmt.Println` several things, separated by commas. It prints them one after another, with a space in between.

:::{tip} Predict
What is `7 / 2` in Go?
:::

```go
package main

import "fmt"

func main() {
	fmt.Println(2, "+", 3, "=", 2+3)
	fmt.Println("7 / 2 =", 7/2)
	fmt.Println("7.0 / 2.0 =", 7.0/2.0)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-2.json","config":{"etiqueta":"numbers","idea":"What goes between quotes is printed as it is. What doesn't is worked out first.","titulo":"Text and math"}}
```

`7 / 2` gives **3**. `7` and `2` are integers, and dividing two integers gives an integer: the decimals are dropped, without rounding. `7.0` and `2.0` have decimals, and the result is 3.5.

### 3 · A clean counter

This program does the same thing as the first one. But someone has left a tool on the counter, the `os` package, and hasn't used it.

:::{tip} Predict
What will Go do: work, warn you or refuse?
:::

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
{"archivo":"datos/trazas/01-compilar-3.json","config":{"etiqueta":"does not compile","idea":"When you ask for several packages, they go in parentheses, one per line. Here there's one too many.","titulo":"Something left over"}}
```

It refuses. This is how to read the message:

- `./program.go:5:2:` is the place: the file, line 5 and column 2.
- `"os" imported and not used` is what is wrong: `os` has been asked for, and nobody uses it.

In other languages, leaving something unused doesn't matter or, at most, earns you a warning. In Go it's an error, and the same goes for variables, as you'll see in chapter 2. The reason is the one in any professional kitchen: anything on the counter that nobody uses gets in the way. And sometimes it's a sign that you've made a slip.

:::{important} Go doesn't warn: it's either fine or it isn't
The Go compiler has no warnings. Either the program is right and the compiler keeps quiet, or there is an error and there is no program.
:::

### 4 · The brace, in its place

Another error, and this one surprises everybody. The pieces are the same ones as in Hello, world. The only thing that has moved is the brace that opens `main`.

```go
package main

import "fmt"

func main()
{
	fmt.Println("Hello, world")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-4.json","config":{"etiqueta":"does not compile","idea":"In many languages, the brace can go on the next line. In Go, it can't.","titulo":"The brace that moves down a line"}}
```

The message talks about a semicolon, and there is none in the program. Go put it there.

Go's statements end with a semicolon, but you don't have to type it: when a line looks finished, **the compiler adds it at the end**. And `func main()` looks finished. So Go has read `func main();`, a function with nothing inside, and then it has run into a brace that made no sense.

That's why the opening brace always goes at the end of its line. There's no arguing about how to lay out the code, because in Go there is only one way. And there is a command that does it for you:

```text
gofmt -w program.go
```

It puts the spaces, the indents and the line breaks in their place. Most editors set up for Go run it when you save. It fixes the layout, not the errors: with the brace in the wrong place, it complains too.

### 5 · A failure in the middle of service

Not everything can be checked before opening. There are programs that compile without a single complaint and fail later: a file is missing, or someone types letters where a number was supposed to go. When a Go program can't go on, it **panics**. The `panic` function makes that happen on purpose.

```go
package main

import "fmt"

func main() {
	fmt.Println("We're open")
	panic("out of gas")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/01-compilar-5.json","config":{"etiqueta":"panic","idea":"The program is well written, and the compiler says nothing. You only see the failure when it runs.","titulo":"The panic"}}
```

Line 6 prints, and on line 7 the program stops. The message says why, `out of gas`, and where, `program.go:7`.

When it ends, every program leaves a number for whoever started it: the **exit code**. 0 means that everything went well. A panic leaves a 2, and that's why the last line says `exit status 2`.

Notice something else. In the middle of the message it says `goroutine 1 [running]`. You haven't asked for any goroutine, but there is one. It's the one that runs `main`. Every Go program has at least that one, and in Part IV you'll launch many more.

### 6 · Opening the lunch box

Go back to Hello, world and pack it with `go build`:

```text
$ go build program.go
$ ./program
Hello, world
```

The file `program` is 2.3 MB. It seems like a lot for a greeting, and it's because of what it carries inside: besides your seven lines, everything that `fmt` needs and a part of Go, the **runtime**, which goes along with the program while it runs.

In exchange, you can give it to anyone, even to someone with a different system: from Linux or from a Mac, this command cooks a lunch box for Windows, `program.exe`.

```text
GOOS=windows go build program.go
```

`GOOS` is the system you're cooking for (*Go Operating System*). Go 1.27 can do it for 47 combinations of system and processor.

::::{div}
:class: afondo
### 7 · What is inside the lunch box

You can look. `go list -deps` tells you which packages it takes to compile a program:

```text
$ go list -deps program.go | wc -l
60
```

That's sixty, counting yours, to print `Hello, world`. `fmt` needs other packages, and those need others.

And `go tool nm` lists the functions in the executable:

```text
$ go tool nm program | grep -c ' T main\.'
1
$ go tool nm program | grep -ci ' t runtime\.'
1299
```

One is yours, `main.main`. From the runtime there are 1299. In there are the two pieces that make Go special, and each one has its chapter in Part V: the **scheduler**, which decides which goroutine works at each moment, and the **garbage collector**, which frees the memory that is no longer used.

On Linux, a program usually looks for the C library on the computer. This one doesn't:

```text
$ ldd program
	not a dynamic executable
```

It doesn't look for anything outside itself. This is called **static linking**, and it's the lunch box.

A real project has many files, and it lives in a folder with a card, `go.mod`, which says what it's called and which version of Go it's made with. `go mod init hello` creates it, and then `go run .`, “start what is in this folder”, is all you need. You'll see it in chapter 23.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Starting it | `go run program.go` | `python3 program.py` | `rustc program.rs` and then `./program` |
| What you give your friend | The lunch box | The recipe, and she has to install Python | The lunch box |
| If you leave something unused | It doesn't compile | It says nothing | It warns you, and it compiles |
| `7 / 2` | 3 | 3.5 | 3 |
| `7 / 2.0` | 3.5 | 3.5 | It doesn't compile |

Checked with Go 1.27, Python 3.13 and Rust 1.97. In Go, `7 / 2.0` gives 3.5 because both numbers are written in the program. With variables it's another story, which you'll read in chapter 2.
:::

## Connections

- **History.** As Rob Pike, one of its authors, [tells it](https://go.dev/talks/2012/splash.article), legend has it that Go was conceived while he and his colleagues waited for a Google program to compile. It took 45 minutes. That's why compiling fast is an obsession in Go, and it's also where the fuss about unused packages comes from: every package you ask for has to be compiled.
- **Recipe or lunch box** is the difference between an **interpreter** and a **compiler**. The [Python book](https://python.antonychanes.com/en/) tells the other half.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"c","ruta":"/chapters/compiling","texto":"The same path, with GCC, and the four stages between the text and the executable."},
{"libro":"rust","ruta":"/capitulos/compilar","texto":"A compiler that takes longer and checks much more: a takeoff checklist, item by item."},
{"libro":"cpp","texto":"The giant programs that took 45 minutes to compile were written in C++. Here you see why."},
{"libro":"haskell","ruta":"/capitulos/ghci","texto":"The other extreme: a language in which printing to the terminal is a very serious matter."}
]}
```

## What is still missing

The programs in this chapter don't keep anything: the frame of `main` is empty. To keep a number you need a **variable**. And that raises a cook's question: if you set out a bowl and haven't put anything in it yet, what is inside? In C, there's whatever the last person left. In Go, there isn't.

## Exercises

1. **Your greeting.** Change Hello, world so that it prints two lines: `Hello, I'm`, and your name on the second one. Do it with two `fmt.Println` calls. Can it be done with just one? Hint: inside a string, `\n` is a line break.

2. **Divisions.** What does `fmt.Println(10/4, 10%4, 10.0/4.0)` print? The `%` operator gives the remainder of the integer division. Predict it before you check.

3. **The counter, the other way around.** In section 3 there was one package too many. What if one is missing? Delete the line `import "fmt"` from Hello, world and read the message.

4. **In lowercase.** Type `fmt.println("Hello")`, with a lowercase `p`. What does the compiler suggest in parentheses?

5. **Without the `ln`.** There is also a `fmt.Print`. What do you think these two lines print, one after the other?

   ```text
   fmt.Print("Hello")
   fmt.Print("Goodbye")
   ```

6. **Before opening or in the middle of service?** Without running anything, say which of these failures the compiler finds and which ones you only see when the program runs: (a) a brace is missing; (b) the file the program wants to read doesn't exist; (c) there's one `import` too many; (d) `panic("end")`.

::::{div}
:class: afondo
7. **Choosing the exit code.** `os.Exit(3)` ends the program on the spot with code 3. Write a program that says `Something went wrong` and ends like that. How is what you see in the terminal different from what you see with a panic? Don't forget to import `os`.

8. **Who did it?** Run the program from exercise 7 in two ways: with `go run program.go`, and with `go build program.go` followed by `./program`. After each one, type `echo $?`, which shows the last exit code. Why don't you get the same thing?
::::

## Answers

1. With two: `fmt.Println("Hello, I'm")` and `fmt.Println("Tony")`. With just one: `fmt.Println("Hello, I'm\nTony")`. They print the same thing.
2. `2 2 2.5`. `10/4` divides two integers and gives 2; the remainder, `10%4`, is also 2; `10.0/4.0` has decimals and gives 2.5.
3. It doesn't compile: `undefined: fmt`. Nobody has defined `fmt`. You have to ask for the tool before you use it.
4. It says `undefined: fmt.println (but have Println)`: there is no `fmt.println`, but there is a `Println`. In Go, capital letters matter: the functions in a package that can be used from outside start with a capital letter.
5. `HelloGoodbye`, all run together and without ending the line. `Print` doesn't add the line break; `Println` does (the *ln* comes from *line*).
6. The compiler finds (a) and (c). The other two you only see when the program runs: (b) because it depends on which files are on that computer that day, and (d) because the program is well written; what stops it is what it does.

::::{div}
:class: afondo
7. The program is:

   ```text
   package main

   import (
       "fmt"
       "os"
   )

   func main() {
       fmt.Println("Something went wrong")
       os.Exit(3)
   }
   ```

   With `os.Exit` you only get what you printed yourself and, if you use `go run`, `exit status 3`. With a panic you also get the message that says which line it was on. `os.Exit` is a planned exit; a panic is a failure.
8. With `go run` you get 1, and with `./program`, 3. In the first case, the one that ends is `go`: it has seen that your program ended with a 3, it tells you so (`exit status 3`) and then it ends with a 1, which is its way of saying “something failed”. In the second case, the one that ends is your program.
::::
