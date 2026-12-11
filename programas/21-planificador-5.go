package main

import (
	"fmt"
	"runtime"
	"sync"
)

func cocina(pedidos chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	p := <-pedidos
	fmt.Println("cocino", p)
}

func limpiar(wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("barra limpia")
}

func main() {
	runtime.GOMAXPROCS(1)
	pedidos := make(chan string)
	var wg sync.WaitGroup
	wg.Add(2)
	go cocina(pedidos, &wg)
	go limpiar(&wg)
	pedidos <- "caldo"
	fmt.Println("pedido entregado")
	wg.Wait()
}
