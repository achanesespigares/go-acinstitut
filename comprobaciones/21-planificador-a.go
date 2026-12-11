package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	// cuánto ocupa una goroutine: 100 000 esperando en un canal
	var antes, despues runtime.MemStats
	runtime.ReadMemStats(&antes)
	espera := make(chan struct{})
	var wg sync.WaitGroup
	for range 100_000 {
		wg.Go(func() { <-espera })
	}
	runtime.ReadMemStats(&despues)
	porCada := float64(despues.StackInuse-antes.StackInuse) / 100_000
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())
	fmt.Println("pila de cada una, entre 2 y 3 KB:", porCada >= 2048 && porCada < 3072)
	close(espera)
	wg.Wait()

	// ejercicio 3: con un solo fogón, 1000 goroutines que duermen 1 s (aquí, 100 ms)
	runtime.GOMAXPROCS(1)
	u := 100 * time.Millisecond
	t := time.Now()
	for range 1000 {
		wg.Go(func() { time.Sleep(u) })
	}
	fmt.Println("con 1000 a la vez dentro:", runtime.NumGoroutine())
	wg.Wait()
	fmt.Println("1000 esperas de una unidad duran:", int64(time.Since(t).Round(u)/u), "unidad")
}
