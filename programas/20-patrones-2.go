package main

import (
	"fmt"
	"sync"
	"time"
)

func cocinero(patatas <-chan int, peladas chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range patatas {
		time.Sleep(time.Second)
		peladas <- p
	}
}

func main() {
	patatas := make(chan int, 6)
	for p := range 6 {
		patatas <- p
	}
	close(patatas)
	peladas := make(chan int, 6)
	var wg sync.WaitGroup
	for range 3 {
		wg.Add(1)
		go cocinero(patatas, peladas, &wg)
	}
	wg.Wait()
	fmt.Println(len(peladas), "patatas peladas")
}
