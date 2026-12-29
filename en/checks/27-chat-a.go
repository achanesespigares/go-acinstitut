// Chapter 27: the chat from section 4, as it is, on 127.0.0.1 and on a free port, with three
// people who connect over the real network. Each one reads exactly the lines they expect, so
// that the order is always the same, and at the end what each one has read is printed.
package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"slices"
	"strings"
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

// a person: they connect, and read and write in the order of the conversation
type person struct {
	conn   net.Conn
	reader *bufio.Scanner
	got    []string
}

func connect(dir string) *person {
	c, err := net.Dial("tcp", dir)
	if err != nil {
		log.Fatal(err)
	}
	return &person{conn: c, reader: bufio.NewScanner(c)}
}

func (p *person) readOne() {
	if p.reader.Scan() {
		p.got = append(p.got, p.reader.Text())
	} else {
		p.got = append(p.got, "(it's over)")
	}
}

func (p *person) say(s string) { fmt.Fprintln(p.conn, s) }

func main() {
	door, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go room()
	go func() {
		for {
			conn, err := door.Accept()
			if err != nil {
				return
			}
			go serve(conn)
		}
	}()
	dir := door.Addr().String()

	ana := connect(dir)
	ana.readOne() // What's your name?
	ana.say("Ana")
	ana.readOne() // Ana has joined

	luis := connect(dir)
	luis.readOne()
	luis.say("Luis")
	luis.readOne() // Luis has joined
	ana.readOne()  // Luis has joined

	marta := connect(dir)
	marta.readOne() // What's your name?
	marta.conn.Close()

	ana.say("any croquetas left?")
	ana.readOne()
	luis.readOne()
	luis.say("two")
	ana.readOne()
	luis.readOne()
	luis.conn.Close()
	ana.readOne() // Luis has left
	ana.conn.Close()

	for _, p := range []struct {
		n string
		p *person
	}{{"Ana", ana}, {"Luis", luis}, {"Marta", marta}} {
		fmt.Printf("%-6s %s\n", p.n+":", strings.Join(p.p.got, " | "))
	}
}
