// Chapter 27, exercises and In depth: each variant is a separate program that is run with go run,
// with a single burner, as in the viewer.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const room1 = `package main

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
	messages <- Message{"Ana", "any croquetas left?"}
	joining <- luis
	messages <- Message{"Luis", "two"}
	time.Sleep(time.Second)
}
`

const room2 = `package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
)

func room(joining, leaving <-chan chan string, messages <-chan string, closes bool) {
	var clients []chan string
	for {
		select {
		case c := <-joining:
			clients = append(clients, c)
		case c := <-leaving:
			clients = slices.DeleteFunc(clients, func(x chan string) bool { return x == c })
			if closes {
				close(c)
			}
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
	closes := CLOSES
	joining, leaving := make(chan chan string), make(chan chan string)
	messages := make(chan string)
	go room(joining, leaving, messages, closes)
	ana, luis := make(chan string), make(chan string)
	go screen("Ana", ana)
	go screen("Luis", luis)
	joining <- ana
	joining <- luis
	messages <- "Ana: any croquetas left?"
	leaving <- luis
	time.Sleep(time.Second)
	fmt.Println("goroutines alive:", runtime.NumGoroutine())
}
`

const echo = `package main

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
	"strings"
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
		out <- strings.ToUpper("echo: " + text)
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
`

const plainEcho = `package main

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
`

const deafRoom = `package main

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
				select {
				case c <- line:
				default: // their buffer is full: for them, this line is lost
				}
			}
		}
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	joining := make(chan chan string)
	messages := make(chan string)
	go room(joining, messages)
	asleep := make(chan string, BUFFER)
	joining <- asleep
	LINES
	fmt.Println("sent")
	fmt.Println("the one asleep has", len(asleep), "in their channel:")
	for len(asleep) > 0 {
		fmt.Println(" ", <-asleep)
	}
}
`

const many = `package main

import (
	"fmt"
	"runtime"
)

func main() {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	wait := make(chan struct{})
	const n = 100000
	for range n {
		go func() { <-wait }()
	}
	runtime.ReadMemStats(&after)
	fmt.Println("goroutines:", runtime.NumGoroutine())
	kb := float64(after.StackInuse-before.StackInuse+after.HeapInuse-before.HeapInuse) / n / 1024
	fmt.Println("each one takes up between 2 and 3 KB:", kb >= 2 && kb < 3)
	close(wait)
}
`

var base string

func run(name, source string) {
	dir := filepath.Join(base, name)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+name+"\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0o644)
	c := exec.Command("go", "run", ".")
	c.Dir = dir
	c.Env = append(os.Environ(), "GOPROXY=off")
	out, err := c.CombinedOutput()
	fmt.Print(string(out))
	if err != nil {
		fmt.Println("(it fails:", err, ")")
	}
}

func main() {
	var err error
	base, err = os.MkdirTemp("", "chat")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	fmt.Println("Exercise 1: Luis joins after Ana's question")
	run("one", room1)
	fmt.Println("\nExercise 2: Luis leaves after Ana's question")
	run("two", strings.Replace(room2, "CLOSES", "true", 1))
	fmt.Println("\nSection 3: the echo with net.Pipe")
	run("three", plainEcho)
	fmt.Println("\nExercise 4: the echo in capital letters")
	run("four", echo)
	fmt.Println("\nExercise 6: the room doesn't close Luis's channel")
	run("six", strings.Replace(room2, "CLOSES", "false", 1))
	fmt.Println("\nSection 5: a buffer of 1, two lines")
	run("five", strings.NewReplacer("BUFFER", "1", "LINES", "messages <- \"Ana: hello\"\n\tmessages <- \"Ana: anyone there?\"").Replace(deafRoom))
	fmt.Println("\nExercise 7: a buffer of 2, three lines")
	run("seven", strings.NewReplacer("BUFFER", "2", "LINES", "messages <- \"Ana: one\"\n\tmessages <- \"Ana: two\"\n\tmessages <- \"Ana: three\"").Replace(deafRoom))
	fmt.Println("\nExercise 8: a hundred thousand goroutines waiting")
	run("eight", many)
}
