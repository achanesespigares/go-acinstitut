---
title: 'Project: a live chat'
subtitle: The expediter at the pass
---

```{anywidget} ../widgets/rutas.mjs
{}
```

## Starting point

In a big kitchen, in the middle of service, nobody talks from station to station. There's someone at the **pass**, the expediter, who receives the tickets from the dining room and **calls them out**: “Two bravas and one croquetas!” All the stations hear it at once, and each one answers “Heard!” If the grill has something to say, it tells the expediter, and the expediter calls it out for everybody. Whoever comes in halfway through service starts hearing from that moment on; whoever leaves stops hearing.

That's what a **chat** is. Each person connects from their own computer, and what one of them writes, everybody reads. Nobody talks to anybody directly: it all goes through a goroutine in the middle, the **room**, which repeats it. And there's a problem that any expediter knows: if a station never answers, does the expediter stand there waiting for it, with the whole kitchen at a standstill?

## The question

How do you write a program that serves several people connected over the network at the same time, who write whenever they like, without knowing how many there will be or when they're going to arrive or leave? And how do you keep a single slow person from stopping all the others?

## The idea

| | In the kitchen | In Go |
|---|---|---|
| **the expediter** | receives and calls out for everybody | a goroutine, `room`, with a `select` (chapter 17) |
| **what comes in** | tickets, who joins, who leaves | three channels: `messages`, `joining` and `leaving` |
| **the stations that are listening** | a list of them, in the expediter's head | a slice of channels, one per person, that only `room` touches |
| **each person** | hearing and talking at the same time | two goroutines: one reads what they write, the other sends them what is called out |
| **the door** | whoever arrives comes in | `net.Listen` and `Accept`: one connection per person |
| **the deaf station** | the expediter is left waiting | an unbuffered channel blocks `room`; with a buffer and a `select` with `default`, it doesn't |

The list of who is there is kept by **a single goroutine**, the `room`, and nobody else touches it: there's no need for a lock (chapter 18). The others ask it for things through channels. It's the motto from chapter 16 taken to a whole program: don't communicate by sharing memory; share memory by communicating.

The design comes from the chat server in *The Go Programming Language*, by Donovan and Kernighan (chapter 8), the classic Go book, with a kitchen added.

## Building it

### 1 · The room

:::{tip} Predict
Ana and Luis join the room, and then each of them writes something. Who reads what? In what order do the four lines come out?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"time"
)

type Message struct {
	From, Text string
}

func room(joining <-chan chan string, messages <-chan Message) {
	var clients []chan string
	for {
		select {
		case c := <-joining:
			clients = append(clients, c)
		case m := <-messages:
			line := m.From + ": " + m.Text
			for _, c := range clients {
				c <- line
			}
		}
	}
}

func screen(name string, c <-chan string) {
	for line := range c {
		fmt.Println("[" + name + "] " + line)
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	joining := make(chan chan string)
	messages := make(chan Message)
	go room(joining, messages)
	ana, luis := make(chan string), make(chan string)
	go screen("Ana", ana)
	go screen("Luis", luis)
	joining <- ana
	joining <- luis
	messages <- Message{"Ana", "any croquetas left?"}
	messages <- Message{"Luis", "two"}
	time.Sleep(time.Second)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/27-chat-1.json","config":{"etiqueta":"room","idea":"A goroutine that receives everything and repeats it to everybody.","titulo":"The expediter","nombres":{"screen":"Ana's screen","screen 2":"Luis's screen"}}}
```

Both of them read both lines, their own included: the room repeats them to **everybody**. Ana's come out first because in the viewer there's only one burner: when the room passes the line to Ana's screen, the screen gets going and prints it, and Luis's waits its turn (chapter 21). With several burners, the order between screens isn't promised; the order of the lines on the same screen is.

Notice what **isn't** there. The list `clients` is a variable of `room`, and nobody else sees it: joining means sending your channel through `joining`, and talking means sending a `Message` through `messages`. The `select` sees to whatever comes first, one thing at a time, so two goroutines never touch the list at the same time. No lock and no race.

Each screen is a goroutine that loops over its channel with `for … range` and prints what it gets. And since `room` never finishes (a `for` without a condition), `main` waits for a second before finishing, so that the screens can print.

### 2 · Joining and leaving

:::{tip} Predict
Now Luis leaves the room **before** Ana writes. What does Luis's screen print? Does it read Ana's question?
:::

```go
package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
)

func room(joining, leaving <-chan chan string, messages <-chan string) {
	var clients []chan string
	for {
		select {
		case c := <-joining:
			clients = append(clients, c)
		case c := <-leaving:
			clients = slices.DeleteFunc(clients, func(x chan string) bool { return x == c })
			close(c)
		case line := <-messages:
			for _, c := range clients {
				c <- line
			}
		}
	}
}

func screen(name string, c <-chan string) {
	for line := range c {
		fmt.Println("[" + name + "] " + line)
	}
	fmt.Println("[" + name + "] (gone)")
}

func main() {
	runtime.GOMAXPROCS(1)
	joining, leaving := make(chan chan string), make(chan chan string)
	messages := make(chan string)
	go room(joining, leaving, messages)
	ana, luis := make(chan string), make(chan string)
	go screen("Ana", ana)
	go screen("Luis", luis)
	joining <- ana
	joining <- luis
	leaving <- luis
	messages <- "Ana: any croquetas left?"
	time.Sleep(time.Second)
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/27-chat-2.json","config":{"etiqueta":"leaving","idea":"Whoever leaves stops hearing, and their screen goes off.","titulo":"The one who leaves","nombres":{"screen":"Ana's screen","screen 2":"Luis's screen"}}}
```

Luis doesn't read the question: when Ana writes, he's no longer on the list. His screen prints `(gone)` and finishes. When the room receives Luis's channel through `leaving`, it does two things. It takes it off the list with `slices.DeleteFunc` (comparing channels: two channels are equal if they're the same one). And it **closes** it: the `for … range` of Luis's screen ends, and the goroutine along with it (chapter 16).

The room does the closing, and not Luis, because of the rule from chapter 16: a channel is closed by whoever hands over through it. If Luis closed it and the room sent him a line right after that, it would be a panic (`send on closed channel`). Since only the room hands over and only the room closes, that can't happen.

As for the `time.Sleep` at the end: the viewer's clock jumps to second 1 when nobody has anything left to do (chapter 15).

### 3 · A connection, in memory

:::{tip} Predict
`net.Pipe` gives you the two ends of a connection, without a network. Why does `serve` start another goroutine, `write`, instead of doing the writing itself?
:::

An echo: whatever the client writes, the server sends back.

```go
package main

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
)

func write(conn net.Conn, out <-chan string) {
	for line := range out {
		fmt.Fprintln(conn, line)
	}
}

func serve(conn net.Conn) {
	out := make(chan string)
	go write(conn, out)
	reader := bufio.NewScanner(conn)
	for reader.Scan() {
		text := reader.Text()
		out <- "echo: " + text
	}
	close(out)
}

func main() {
	runtime.GOMAXPROCS(1)
	server, client := net.Pipe()
	go serve(server)
	fmt.Fprintln(client, "hello")
	reply := bufio.NewScanner(client)
	reply.Scan()
	fmt.Println(reply.Text())
	client.Close()
}
```

It prints `echo: hello`. A person who is connected does two things **at the same time** and in no fixed order: they write whenever they like, and they get lines when others write. A single goroutine can't wait for both things: if it's waiting for the person to write (`reader.Scan()`), it can't send them what the others say. So each connection has two. `serve` **reads**: each line that comes in through the connection. `write` **writes**: everything it gets through its channel `out`. Between the two of them is the channel.

A network connection, in Go, is a `net.Conn`: something you can read from and write to, like a file. `net.Pipe()` gives you the two ends of a connection **in memory**, without a network: what is written at one end is read at the other. That way you can test it without a network. With a real connection, the code of `serve` and `write` is exactly the same: it doesn't know whether there's a `Pipe` on the other side or a person on another continent.

`bufio.NewScanner(conn)` reads the connection line by line (`Scan` waits for a whole one to arrive and `Text` gives it to you without the line break), and `fmt.Fprintln(conn, …)` writes to it, like `Println` on the screen. When the other side closes (`client.Close()`), `Scan` returns `false` and the `for` ends.

### 4 · The whole chat

:::{tip} Predict
With the three pieces, how many goroutines does the chat have with three people connected?
:::

Seven: `main`, which opens the door, the `room`, and two per person. The complete program:

```go
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"slices"
)

var (
	joining  = make(chan chan string)
	leaving  = make(chan chan string)
	messages = make(chan string)
)

func room() {
	var clients []chan string
	for {
		select {
		case c := <-joining:
			clients = append(clients, c)
		case c := <-leaving:
			clients = slices.DeleteFunc(clients, func(x chan string) bool { return x == c })
			close(c)
		case line := <-messages:
			for _, c := range clients {
				c <- line
			}
		}
	}
}

func write(conn net.Conn, out <-chan string) {
	for line := range out {
		fmt.Fprintln(conn, line)
	}
}

func serve(conn net.Conn) {
	defer conn.Close()
	out := make(chan string)
	go write(conn, out)
	fmt.Fprintln(conn, "What's your name?")
	reader := bufio.NewScanner(conn)
	if !reader.Scan() {
		close(out)
		return
	}
	who := reader.Text()
	joining <- out
	messages <- who + " has joined"
	for reader.Scan() {
		messages <- who + ": " + reader.Text()
	}
	leaving <- out
	messages <- who + " has left"
}

func main() {
	door, err := net.Listen("tcp", "localhost:8000")
	if err != nil {
		log.Fatal(err)
	}
	go room()
	for {
		conn, err := door.Accept()
		if err != nil {
			log.Print(err)
			continue
		}
		go serve(conn)
	}
}
```

`net.Listen("tcp", "localhost:8000")` opens the **door**: port 8000 on your computer. `Accept` waits for someone to arrive and gives you their connection; `main` starts a goroutine to serve it and goes back to the door right away. If two people arrive at once, the second one doesn't wait for the first one to be done: each of them has their own goroutines (chapter 15).

To try it out: `go run chat.go` in one terminal, and in two others, `nc localhost 8000` (or `telnet localhost 8000`). Type your name, and then whatever you like. In the book's checks, a program plays three people at once, over the real network (on `127.0.0.1`), and this is what each of them reads:

```text
Ana:   What's your name? | Ana has joined | Luis has joined | Ana: any croquetas left? | Luis: two | Luis has left
Luis:  What's your name? | Luis has joined | Ana: any croquetas left? | Luis: two
Marta: What's your name?   (and she leaves without saying her name)
```

Marta connects and closes without writing anything: `Scan` returns `false` the first time, `serve` closes `out` (that's how `write` finishes) and leaves without having joined the room. `defer conn.Close()` closes the connection in every case (chapter 5).

::::{div}
:class: afondo
### 5 · The deaf station

:::{tip} Predict
In the room there's a client that never reads its channel. Ana writes twice. Does `main` get to print `sent`?
:::

```go
package main

import (
	"fmt"
	"runtime"
)

func room(joining <-chan chan string, messages <-chan string) {
	var clients []chan string
	for {
		select {
		case c := <-joining:
			clients = append(clients, c)
		case line := <-messages:
			for _, c := range clients {
				c <- line
			}
		}
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	joining := make(chan chan string)
	messages := make(chan string)
	go room(joining, messages)
	asleep := make(chan string)
	joining <- asleep
	messages <- "Ana: hello"
	messages <- "Ana: anyone there?"
	fmt.Println("sent")
}
```

```{anywidget} ../widgets/traza-go.mjs
{"archivo":"datos/trazas/27-chat-3.json","config":{"etiqueta":"deadlock","idea":"A client that doesn't read stops the room, and everybody else.","titulo":"The expediter, waiting"}}
```

No. The room is left waiting to hand over the first line to the client that is asleep, through an unbuffered channel: until the client picks it up, the room doesn't move on. And while it waits, it doesn't see to `messages`, so `main` is left waiting too, at the second message. Since there's nobody else here, Go sees it: `all goroutines are asleep - deadlock!`. In the real chat you wouldn't see anything: `main` is still at the door, and everybody else is hanging without knowing why.

Over the network the same thing happens: if someone stops reading their connection (their computer freezes, or they lose the signal in a tunnel), before long their `write` is left waiting at `Fprintln`, their channel stops emptying and **the whole room comes to a standstill**. One slow person can't be allowed to stop everybody.

The fix: the room should never wait. A buffered channel for each person, and the room hands over to it with a `select` with `default` (chapter 17):

```go
case line := <-messages:
	for _, c := range clients {
		select {
		case c <- line:
		default: // their buffer is full: for them, this line is lost
		}
	}
```

and in `serve`, `out := make(chan string, 16)`. Whoever falls behind loses lines, but the rest go on. It's a decision, not a detail: a chat can lose lines; a bank can't (there you'd have to disconnect the slow one, or keep their messages somewhere else). With the client asleep above and a buffer of 1, `main` prints `sent`: the one asleep keeps the first line, and the second one is lost for them.
::::

:::{admonition} The same idea in three languages
:class: seealso
| | Go | Python | Rust |
|---|---|---|---|
| Opening the door | `net.Listen` and `Accept` | `asyncio.start_server` | `std::net::TcpListener` |
| One person | two goroutines | a coroutine with `async`/`await` | one or two threads, or `tokio` tasks |
| The room | a goroutine and a `select` | a coroutine, or the shared list on a single thread | a thread with an `mpsc` channel; there's no `select` in the standard library |
| Many connections | thousands of goroutines, just like that | many coroutines on a single thread | with threads, one per connection; with thousands, `tokio` |

Checked with Go 1.27, Python 3.13 and Rust 1.97.
:::

## Connections

- **History.** One of the first chats for several people at once was *Talkomatic*, on the PLATO system at the University of Illinois, written by Doug Brown and David R. Woolley in the fall of 1973: up to five people per channel, each with their own piece of the screen, and every letter appeared on the others' screens as it was being typed. The chat in this chapter follows the one by Donovan and Kernighan, *The Go Programming Language* (Addison-Wesley, 2015), which uses it as an example of goroutines and channels.
- **Math.** With $n$ people, if each one talked directly to every other one you'd need $n(n-1)/2$ connections: 45 with ten people, 4950 with a hundred. With the room in the middle, $n$: it's a **star**, a graph with one node in the center and all the others joined only to it. In exchange, everything goes through the center.
- **Back of the envelope.** If ten people each write one line per second, the room hands over $10 \times 10 = 100$ lines per second; with a thousand people, a million. What the room does grows with the square of the number of people: that's why big chats are split into small rooms.

```{anywidget} ../widgets/hilo.mjs
{"hilos":[
{"libro":"rust","ruta":"/chapters/threads","texto":"In Rust, threads and mpsc channels: several hand over, one receives, like the room."},
{"libro":"python","ruta":"/chapters/dictionaries","texto":"In Python, dictionaries: the list of who is there, with names."}
]}
```

## What is still missing

This chapter is the end of the book. It started with a `Hello, world` that is translated into a lunch box, and it ends with a program that serves anyone who connects, all at once, without locks. What lies ahead is whatever you build with this: web servers (`net/http` handles each connection in its own goroutine, like `serve`), tools for the terminal and programs that split up the work among several machines.

What is still missing in this last chapter is in the chat itself: what if a million people used it? A single room, in a single program, on a single computer, is no longer enough: you'd have to split it among several computers that talk to each other. That's where **distributed systems** begin, and another book.

## Exercises

1. **Predict.** In the program from section 1, Luis joins **after** Ana asks. What does each screen print?

2. **Predict.** In the one from section 2, Luis leaves **after** Ana asks. What does Luis's screen print?

3. **Write.** In `serve`, make the line `/quit` take the person out of the room, just as closing the connection does.

4. **Write.** In section 3, have `serve` answer in capital letters (`strings.ToUpper`, chapter 7). What does `main` print with `"hello"`?

5. **Count.** With 4 people connected, how many goroutines does the chat have? And how many lines does the room hand over if each of them writes 3 times?

6. **Break it.** What happens if in section 2 the room **doesn't** close Luis's channel when it takes it off the list?

::::{div}
:class: afondo
7. **Predict.** With the fix from section 5, a buffer of 2 and the client asleep, Ana writes three lines. How many does the one asleep have in their channel? Which ones?

8. **Measure.** How much does a person who is asleep take up in the chat? Start a hundred thousand goroutines waiting on a channel and look at `runtime.NumGoroutine()` and the memory with `runtime.ReadMemStats` (chapter 22).
::::

## Answers

1. `[Ana] Ana: any croquetas left?`, `[Luis] Luis: two` and `[Ana] Luis: two`. Luis doesn't read Ana's question: when it was called out, he wasn't there yet.

2. `[Luis] Ana: any croquetas left?` and then `[Luis] (gone)`: he was on the list when Ana asked, and he leaves afterward.

3. Inside the `for` in `serve`:

   ```text
   for reader.Scan() {
       if reader.Text() == "/quit" {
           break
       }
       messages <- who + ": " + reader.Text()
   }
   ```

   What comes after the `for` (`leaving <- out`, the announcement and the `defer`) is the same as if the person had closed the connection.

4. With `out <- strings.ToUpper("echo: " + text)` it prints `ECHO: HELLO`.

5. Ten: `main`, `room` and two per person. Each line is handed over to all 4, including the one who writes it: $4 \times 3 = 12$ lines, $12 \times 4 = 48$ handovers.

6. Luis's screen doesn't print `(gone)`: it's left waiting at its `for … range` forever, a lost goroutine that nobody is going to wake up (the leak from chapter 19). With `runtime.NumGoroutine()` at the end, there are 4 alive instead of 3. There's no deadlock, because `main` goes on and finishes; in the real chat, it's one more goroutine for each person who leaves, until the program runs out of memory.

7. Two: the first two. The third one arrives with the buffer full, and the `default` throws it away.

8. `runtime.NumGoroutine()` gives 100,001, and each one takes up between 2 and 3 KB (its stack and little else). A million people connected, between 2 and 3 GB just for the goroutines that read, and as much again for the ones that write. With system threads, with 8 MB of stack each, they wouldn't fit.
