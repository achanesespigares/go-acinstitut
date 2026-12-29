---
title: Lab
subtitle: Your program, with its goroutines
---

Here you write your own programs and see them from the inside, like the ones in the chapters: line by line, with each goroutine in its own lane. There are three places to run them, from the most convenient to the most complete. Start with the first one.

## 1 · Right here

Choose an example from the book or write your own, and press **Run**. There's nothing to install.

```{anywidget} ../widgets/laboratorio.mjs
{"config":{"ejemplo":"15-goroutines-3"}}
```

Everything happens in your browser. The first time you press **Run**, the page downloads **the whole of Go**: the real compiler and the real linker, the same ones `go build` uses, converted to WebAssembly, which is the machine language of browsers, and the standard library, already compiled. It comes to about **22 MB**, which the browser keeps for next time. From that moment on, your program doesn't leave your computer: it's compiled here, in a few seconds, and it runs here. It's **Go 1.27.5**, the same one as in this book. The version is on the viewer's label.

But before compiling it, the lab puts a **notice** in front of each statement, on the same line, so that the line numbers don't change. When the program gets to a notice, the notice asks Go about all the goroutines: what state each one is in (running, ready or waiting, and for what) and which line each of its functions is on. It notes that down among what the program prints, and moves on. At the end, the lab separates those snapshots from what your program prints, puts them in order and draws them with the viewer from the chapters.

In the browser, Go doesn't run on Linux but on WebAssembly. The lab changes three things so that it behaves as it does on your computer and in the book:

- A **make-believe clock**, the same one as in the book: a `time.Sleep(3 * time.Second)` doesn't wait three seconds, the clock jumps. That's why the times come out exact and the program finishes right away.
- **A single burner** (`runtime.GOMAXPROCS(1)`, chapter 21): one goroutine running at a time, as in the chapters. In WebAssembly there's no other option.
- The **turns**, as on Linux: the goroutine that has just been started cuts in line (the one in `runnext`, chapter 21), and printing on the screen doesn't give up the turn to another one.

What the lab doesn't have is the **memory**: the variables, the bytes, the walk-in fridge from chapter 22. To look inside the memory you need Delve, the debugger, and Delve only works on your computer. That's how the traces in the chapters were made. Here you see the goroutines, the lines, the clock and what gets printed.

To know whether the lab tells the same story as the book, it's checked with all the programs in the chapters. Each one is compiled and run as it is here, with the notices, and compared with its Delve trace. Today's figure is below the viewer. The output, the ending and the clock always have to come out the same. The steps, almost always. When they don't, it's almost always because the goroutines take turns in a different order: in chapters 1 to 20, the book gives out the turns in order of arrival, and real Go lets the last one to arrive cut in line.

The buttons do the same thing as on your computer:

| Button | On your computer | What it does |
|---|---|---|
| **Run** | `go run program.go` | Compiles and runs. If it doesn't compile, you go through the errors, as in the chapters. |
| **Format** | `gofmt -w program.go` | Writes the program the way everyone writes it in Go, with tabs. This runs in your browser too. |
| **Back to the example** | | Undoes your changes and leaves the example as it was. |

The lab has its limits. If your program takes more than ten real seconds to finish, the lab stops it: the notices slow it down, and a loop that never ends would leave the page waiting forever. If it goes past 3000 steps, the first 3000 are drawn, along with the whole output. There's no network and there are no files, and no keyboard either. And the standard library isn't all there, just the packages that are used the most: `fmt`, `strings`, `strconv`, `sort`, `slices`, `maps`, `math`, `math/big`, `math/rand`, `time`, `sync`, `context`, `errors`, `regexp`, `encoding/json`, `unicode/utf8`, `bufio`, `container/heap`… If you use another one, the lab tells you.

That's why the examples that read *Don Quixote* (chapter 26), the real chat with its network (chapter 27) and the `go test` tests (chapter 24) aren't on the list.

## 2 · In the Playground

The [Go Playground](https://go.dev/play/) is the Go project's own online Go: your program is compiled and run on their servers. To take yours there, use the link next to the buttons, **Open it in the Go Playground**. It's the only thing in the lab that leaves your computer: it saves your program in the Playground and opens it with its own link, which you can share.

There you also have the version of Go in development and the previous one, the whole standard library, `go vet`, tests (a program with `func TestX` runs like `go test`) and several files in the same program. And your program runs on Linux, with several burners. What it doesn't have is the viewer.

## 3 · On your computer

To work as in the book, with your own files, with `go test`, with `-race` and with the debugger, install Go from its download page, [go.dev/dl](https://go.dev/dl/). To have the same version as the book, choose **1.27.5**.

- **Linux**: download the `.tar.gz` file and follow the instructions at [go.dev/doc/install](https://go.dev/doc/install). It's unpacked into `/usr/local/go`, and you have to add `/usr/local/go/bin` to the `PATH`.
- **macOS**: download the `.pkg` package and open it.
- **Windows**: download the `.msi` installer and open it.

Check that it's there by typing `go version` in a terminal. After that, each program lives in its own folder, with its module (chapter 23):

```
mkdir my_program
cd my_program
go mod init my_program
go run .
```

Write your program in a `.go` file inside the folder. `go run -race .` runs it watching for races (chapter 18), and `gofmt -w .` formats it. And to see it from the inside, as in the viewers, install Delve with `go install github.com/go-delve/delve/cmd/dlv@latest` and start with `dlv debug`. With `break main.main`, `continue`, `next`, `print` and `goroutines` you do by hand what Delve did with each program in this book.
