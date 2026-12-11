package main

import (
	"fmt"
	"runtime"
	"sync"
)

// lo que pasa se apunta en un canal (sin escribir en la terminal, que es una llamada al sistema
// y puede ceder el fogón), y main lo escribe al final
var diario = make(chan string, 20)

func cocinar(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	diario <- "listo: " + plato
}

func remover(plato string, wg *sync.WaitGroup) {
	defer wg.Done()
	for vuelta := 1; vuelta <= 2; vuelta++ {
		diario <- fmt.Sprint(plato, " ", vuelta)
	}
}

func cocina(pedidos chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	p := <-pedidos
	diario <- "cocino " + p
}

func limpiar(wg *sync.WaitGroup) {
	defer wg.Done()
	diario <- "barra limpia"
}

func vacia(titulo string) {
	fmt.Println("--", titulo)
	for len(diario) > 0 {
		fmt.Println(<-diario)
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	// justo después de cambiar GOMAXPROCS, muy de vez en cuando, main cede el fogón una vez: así lo
	// cede ya, con la cola vacía, y lo que viene después sale siempre en el mismo orden
	runtime.Gosched()
	var wg sync.WaitGroup
	wg.Add(4)
	for _, p := range []string{"caldo", "guiso", "pan", "postre"} {
		go cocinar(p, &wg)
	}
	wg.Wait()
	vacia("ejercicio 1: cuatro comandas")
	wg.Add(2)
	go remover("caldo", &wg)
	go remover("guiso", &wg)
	wg.Wait()
	vacia("ejercicio 2: sin Gosched")
	pedidos := make(chan string, 1)
	wg.Add(2)
	go cocina(pedidos, &wg)
	go limpiar(&wg)
	pedidos <- "caldo"
	diario <- "pedido entregado"
	wg.Wait()
	vacia("ejercicio 7: el canal con un hueco")
}
