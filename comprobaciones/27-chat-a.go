// Capítulo 27: el chat del apartado 4, tal cual, en 127.0.0.1 y en un puerto libre, con tres
// personas que se conectan por la red de verdad. Cada una lee exactamente las líneas que espera, para
// que el orden sea siempre el mismo, y al final se escribe lo que ha leído cada una.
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
	entran   = make(chan chan string)
	salen    = make(chan chan string)
	mensajes = make(chan string)
)

func sala() {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case c := <-salen:
			clientes = slices.DeleteFunc(clientes, func(x chan string) bool { return x == c })
			close(c)
		case linea := <-mensajes:
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func escribir(conn net.Conn, sale <-chan string) {
	for linea := range sale {
		fmt.Fprintln(conn, linea)
	}
}

func atender(conn net.Conn) {
	defer conn.Close()
	sale := make(chan string)
	go escribir(conn, sale)
	fmt.Fprintln(conn, "¿Cómo te llamas?")
	lector := bufio.NewScanner(conn)
	if !lector.Scan() {
		close(sale)
		return
	}
	quien := lector.Text()
	entran <- sale
	mensajes <- quien + " ha entrado"
	for lector.Scan() {
		mensajes <- quien + ": " + lector.Text()
	}
	salen <- sale
	mensajes <- quien + " se ha ido"
}

// una persona: se conecta y lee y escribe en el orden de la conversación
type persona struct {
	conn  net.Conn
	lee   *bufio.Scanner
	leido []string
}

func conecta(dir string) *persona {
	c, err := net.Dial("tcp", dir)
	if err != nil {
		log.Fatal(err)
	}
	return &persona{conn: c, lee: bufio.NewScanner(c)}
}

func (p *persona) lee1() {
	if p.lee.Scan() {
		p.leido = append(p.leido, p.lee.Text())
	} else {
		p.leido = append(p.leido, "(se acabó)")
	}
}

func (p *persona) dice(s string) { fmt.Fprintln(p.conn, s) }

func main() {
	puerta, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go sala()
	go func() {
		for {
			conn, err := puerta.Accept()
			if err != nil {
				return
			}
			go atender(conn)
		}
	}()
	dir := puerta.Addr().String()

	ana := conecta(dir)
	ana.lee1() // ¿Cómo te llamas?
	ana.dice("Ana")
	ana.lee1() // Ana ha entrado

	luis := conecta(dir)
	luis.lee1()
	luis.dice("Luis")
	luis.lee1() // Luis ha entrado
	ana.lee1()  // Luis ha entrado

	marta := conecta(dir)
	marta.lee1() // ¿Cómo te llamas?
	marta.conn.Close()

	ana.dice("¿quedan croquetas?")
	ana.lee1()
	luis.lee1()
	luis.dice("dos")
	ana.lee1()
	luis.lee1()
	luis.conn.Close()
	ana.lee1() // Luis se ha ido
	ana.conn.Close()

	for _, p := range []struct {
		n string
		p *persona
	}{{"Ana", ana}, {"Luis", luis}, {"Marta", marta}} {
		fmt.Printf("%-6s %s\n", p.n+":", strings.Join(p.p.leido, " | "))
	}
}
