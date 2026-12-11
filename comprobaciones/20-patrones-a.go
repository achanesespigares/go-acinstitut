package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
	"unsafe"
)

// cuántas unidades de tiempo tarda f, redondeado
func rondas(unidad time.Duration, f func()) int64 {
	t := time.Now()
	f()
	return int64(time.Since(t).Round(unidad) / unidad)
}

// apartado 2 y ejercicio 1: n patatas, k cocineros, una unidad por patata
func pelarTodas(n, k int, unidad time.Duration) {
	patatas := make(chan int, n)
	for p := range n {
		patatas <- p
	}
	close(patatas)
	var wg sync.WaitGroup
	for range k {
		wg.Go(func() {
			for range patatas {
				time.Sleep(unidad)
			}
		})
	}
	wg.Wait()
}

// apartado 4 y ejercicio 3: 4 pizzas, h hornos
func hornear(h int, unidad time.Duration) {
	hornos := make(chan struct{}, h)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			hornos <- struct{}{}
			time.Sleep(unidad)
			<-hornos
		})
	}
	wg.Wait()
}

// Cuentas: traer 1, pelar 3, cortar 2, diez patatas
func etapa(entra <-chan int, cuesta time.Duration) <-chan int {
	sale := make(chan int)
	go func() {
		for v := range entra {
			time.Sleep(cuesta)
			sale <- v
		}
		close(sale)
	}()
	return sale
}

// ejercicio 2
func traer(verduras ...string) <-chan string {
	sale := make(chan string)
	go func() {
		for _, v := range verduras {
			sale <- v
		}
		close(sale)
	}()
	return sale
}

func anade(entra <-chan string, que string) <-chan string {
	sale := make(chan string)
	go func() {
		for v := range entra {
			sale <- v + que
		}
		close(sale)
	}()
	return sale
}

// ejercicio 6
func contar(textos []string) []int {
	n := make([]int, len(textos))
	var wg sync.WaitGroup
	for i, t := range textos {
		wg.Go(func() {
			n[i] = utf8.RuneCountInString(t)
		})
	}
	wg.Wait()
	return n
}

func main() {
	u := 100 * time.Millisecond
	fmt.Println("6 patatas, 3 cocineros:", rondas(u, func() { pelarTodas(6, 3, u) }))
	fmt.Println("7 patatas, 3 cocineros:", rondas(u, func() { pelarTodas(7, 3, u) }))
	fmt.Println("6 patatas, 4 cocineros:", rondas(u, func() { pelarTodas(6, 4, u) }))
	for _, h := range []int{2, 1, 4} {
		fmt.Println("4 pizzas,", h, "hornos:", rondas(u, func() { hornear(h, u) }))
	}
	fmt.Println("struct{}{} ocupa", unsafe.Sizeof(struct{}{}), "bytes")
	c := 50 * time.Millisecond
	fmt.Println("cadena 1-3-2, 10 patatas:", rondas(c, func() {
		entra := make(chan int)
		go func() {
			for p := range 10 {
				entra <- p
			}
			close(entra)
		}()
		for range etapa(etapa(etapa(entra, c), 3*c), 2*c) {
		}
	}))
	for v := range anade(anade(anade(traer("patata", "zanahoria"), " lavada"), " pelada"), " y cortada") {
		fmt.Println(v)
	}
	textos := []string{"caña", "pan", "té"}
	fmt.Println(contar(textos))
	fmt.Println([]int{len(textos[0]), len(textos[1]), len(textos[2])})
	fmt.Println(strings.Repeat("-", 3), "goroutines vivas:", runtime.NumGoroutine())
}
