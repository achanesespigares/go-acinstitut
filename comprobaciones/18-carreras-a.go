package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Libreta struct {
	mu      sync.Mutex
	pedidos map[string]int
}

func (l *Libreta) Apunta(plato string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pedidos[plato]++
}

// ejercicio 3
func (l *Libreta) Cuantos(plato string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.pedidos[plato]
}

// ejercicio 4
type Contador struct {
	mu sync.Mutex
	n  int
}

func (c *Contador) Suma() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// ejercicio 8
func reservar(quedan *atomic.Int64) bool {
	for {
		q := quedan.Load()
		if q == 0 {
			return false
		}
		if quedan.CompareAndSwap(q, q-1) {
			return true
		}
	}
}

func main() {
	// ejercicio 1: Luis llega a los 3 segundos
	quedan := 1
	var wg sync.WaitGroup
	vender := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		if quedan > 0 {
			time.Sleep(2 * time.Second)
			quedan--
			fmt.Println(camarero, "vende croquetas")
		}
	}
	wg.Add(2)
	go vender("Ana", 0)
	go vender("Luis", 3)
	wg.Wait()
	fmt.Println("quedan:", quedan)

	// ejercicio 2: el candado, con defer
	quedan = 1
	var mu sync.Mutex
	vender2 := func(camarero string, llega int) {
		defer wg.Done()
		time.Sleep(time.Duration(llega) * time.Second)
		mu.Lock()
		defer mu.Unlock()
		if quedan == 0 {
			fmt.Println(camarero, "no puede: ya no quedan")
			return
		}
		quedan--
		fmt.Println(camarero, "vende croquetas")
	}
	wg.Add(3)
	go vender2("Ana", 0)
	go vender2("Luis", 1)
	go vender2("Marta", 2)
	wg.Wait()
	fmt.Println("quedan:", quedan)

	// ejercicio 3
	libreta := &Libreta{pedidos: map[string]int{}}
	for _, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() { libreta.Apunta(p) })
	}
	wg.Wait()
	fmt.Println(libreta.Cuantos("bravas"), libreta.Cuantos("pulpo"))

	// ejercicio 4, y lo mismo con atomic: 1000 goroutines
	var c Contador
	var servidas atomic.Int64
	for range 1000 {
		wg.Go(func() {
			c.Suma()
			servidas.Add(1)
		})
	}
	wg.Wait()
	fmt.Println(c.n, servidas.Load())

	// ejercicio 7: los dos, en el mismo orden
	var cuchillo, tabla sync.Mutex
	var cortan atomic.Int64
	preparar := func() {
		defer wg.Done()
		cuchillo.Lock()
		time.Sleep(time.Second)
		tabla.Lock()
		cortan.Add(1)
		tabla.Unlock()
		cuchillo.Unlock()
	}
	wg.Add(2)
	go preparar()
	go preparar()
	wg.Wait()
	fmt.Println("cortan el pan:", cortan.Load())

	// ejercicio 8: quedan 3 raciones, piden 5
	var raciones, vendidas atomic.Int64
	raciones.Store(3)
	for range 5 {
		wg.Go(func() {
			if reservar(&raciones) {
				vendidas.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("vendidas:", vendidas.Load(), "quedan:", raciones.Load())
}
