// Capítulo 27, ejercicios y A fondo: cada variante es un programa aparte que se ejecuta con go run,
// con un solo fogón, como en el visualizador.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const sala1 = `package main

import (
	"fmt"
	"runtime"
	"time"
)

type Mensaje struct {
	De, Texto string
}

func sala(entran <-chan chan string, mensajes <-chan Mensaje) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case m := <-mensajes:
			linea := m.De + ": " + m.Texto
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func pantalla(nombre string, c <-chan string) {
	for linea := range c {
		fmt.Println("[" + nombre + "] " + linea)
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	entran := make(chan chan string)
	mensajes := make(chan Mensaje)
	go sala(entran, mensajes)
	ana, luis := make(chan string), make(chan string)
	go pantalla("Ana", ana)
	go pantalla("Luis", luis)
	entran <- ana
	mensajes <- Mensaje{"Ana", "¿quedan croquetas?"}
	entran <- luis
	mensajes <- Mensaje{"Luis", "dos"}
	time.Sleep(time.Second)
}
`

const sala2 = `package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
)

func sala(entran, salen <-chan chan string, mensajes <-chan string, cierra bool) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case c := <-salen:
			clientes = slices.DeleteFunc(clientes, func(x chan string) bool { return x == c })
			if cierra {
				close(c)
			}
		case linea := <-mensajes:
			for _, c := range clientes {
				c <- linea
			}
		}
	}
}

func pantalla(nombre string, c <-chan string) {
	for linea := range c {
		fmt.Println("[" + nombre + "] " + linea)
	}
	fmt.Println("[" + nombre + "] (fuera)")
}

func main() {
	runtime.GOMAXPROCS(1)
	cierra := CIERRA
	entran, salen := make(chan chan string), make(chan chan string)
	mensajes := make(chan string)
	go sala(entran, salen, mensajes, cierra)
	ana, luis := make(chan string), make(chan string)
	go pantalla("Ana", ana)
	go pantalla("Luis", luis)
	entran <- ana
	entran <- luis
	mensajes <- "Ana: ¿quedan croquetas?"
	salen <- luis
	time.Sleep(time.Second)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
}
`

const eco = `package main

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
	"strings"
)

func escribir(conn net.Conn, sale <-chan string) {
	for linea := range sale {
		fmt.Fprintln(conn, linea)
	}
}

func atender(conn net.Conn) {
	sale := make(chan string)
	go escribir(conn, sale)
	lector := bufio.NewScanner(conn)
	for lector.Scan() {
		texto := lector.Text()
		sale <- strings.ToUpper("eco: " + texto)
	}
	close(sale)
}

func main() {
	runtime.GOMAXPROCS(1)
	servidor, cliente := net.Pipe()
	go atender(servidor)
	fmt.Fprintln(cliente, "hola")
	respuesta := bufio.NewScanner(cliente)
	respuesta.Scan()
	fmt.Println(respuesta.Text())
	cliente.Close()
}
`

const ecoPlano = `package main

import (
	"bufio"
	"fmt"
	"net"
	"runtime"
)

func escribir(conn net.Conn, sale <-chan string) {
	for linea := range sale {
		fmt.Fprintln(conn, linea)
	}
}

func atender(conn net.Conn) {
	sale := make(chan string)
	go escribir(conn, sale)
	lector := bufio.NewScanner(conn)
	for lector.Scan() {
		texto := lector.Text()
		sale <- "eco: " + texto
	}
	close(sale)
}

func main() {
	runtime.GOMAXPROCS(1)
	servidor, cliente := net.Pipe()
	go atender(servidor)
	fmt.Fprintln(cliente, "hola")
	respuesta := bufio.NewScanner(cliente)
	respuesta.Scan()
	fmt.Println(respuesta.Text())
	cliente.Close()
}
`

const sorda = `package main

import (
	"fmt"
	"runtime"
)

func sala(entran <-chan chan string, mensajes <-chan string) {
	var clientes []chan string
	for {
		select {
		case c := <-entran:
			clientes = append(clientes, c)
		case linea := <-mensajes:
			for _, c := range clientes {
				select {
				case c <- linea:
				default: // su búfer está lleno: para ella, esta línea se pierde
				}
			}
		}
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	entran := make(chan chan string)
	mensajes := make(chan string)
	go sala(entran, mensajes)
	dormido := make(chan string, BUFER)
	entran <- dormido
	LINEAS
	fmt.Println("enviado")
	fmt.Println("el dormido tiene", len(dormido), "en su canal:")
	for len(dormido) > 0 {
		fmt.Println(" ", <-dormido)
	}
}
`

const muchas = `package main

import (
	"fmt"
	"runtime"
)

func main() {
	var antes, despues runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&antes)
	espera := make(chan struct{})
	const n = 100000
	for range n {
		go func() { <-espera }()
	}
	runtime.ReadMemStats(&despues)
	fmt.Println("goroutines:", runtime.NumGoroutine())
	kb := float64(despues.StackInuse-antes.StackInuse+despues.HeapInuse-antes.HeapInuse) / n / 1024
	fmt.Println("cada una ocupa entre 2 y 3 KB:", kb >= 2 && kb < 3)
	close(espera)
}
`

var base string

func corre(nombre, fuente string) {
	dir := filepath.Join(base, nombre)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+nombre+"\n\ngo 1.27\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(fuente), 0o644)
	c := exec.Command("go", "run", ".")
	c.Dir = dir
	c.Env = append(os.Environ(), "GOPROXY=off")
	out, err := c.CombinedOutput()
	fmt.Print(string(out))
	if err != nil {
		fmt.Println("(falla:", err, ")")
	}
}

func main() {
	var err error
	base, err = os.MkdirTemp("", "chat")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(base)

	fmt.Println("Ejercicio 1: Luis entra después de la pregunta de Ana")
	corre("uno", sala1)
	fmt.Println("\nEjercicio 2: Luis sale después de la pregunta de Ana")
	corre("dos", strings.Replace(sala2, "CIERRA", "true", 1))
	fmt.Println("\nApartado 3: el eco con net.Pipe")
	corre("tres", ecoPlano)
	fmt.Println("\nEjercicio 4: el eco en mayúsculas")
	corre("cuatro", eco)
	fmt.Println("\nEjercicio 6: la sala no cierra el canal de Luis")
	corre("seis", strings.Replace(sala2, "CIERRA", "false", 1))
	fmt.Println("\nApartado 5: búfer de 1, dos líneas")
	corre("cinco", strings.NewReplacer("BUFER", "1", "LINEAS", "mensajes <- \"Ana: hola\"\n\tmensajes <- \"Ana: ¿hay alguien?\"").Replace(sorda))
	fmt.Println("\nEjercicio 7: búfer de 2, tres líneas")
	corre("siete", strings.NewReplacer("BUFER", "2", "LINEAS", "mensajes <- \"Ana: uno\"\n\tmensajes <- \"Ana: dos\"\n\tmensajes <- \"Ana: tres\"").Replace(sorda))
	fmt.Println("\nEjercicio 8: cien mil goroutines esperando")
	corre("ocho", muchas)
}
