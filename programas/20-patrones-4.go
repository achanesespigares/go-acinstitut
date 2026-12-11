package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	hornos := make(chan struct{}, 2)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			hornos <- struct{}{}
			time.Sleep(time.Second)
			<-hornos
		})
	}
	wg.Wait()
	fmt.Println("4 pizzas horneadas")
}
