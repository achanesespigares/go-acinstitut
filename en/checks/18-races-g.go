package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	left := 1
	var mu sync.Mutex
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		mu.Lock()
		if left == 0 {
			fmt.Println(waiter, "can't: none left")
			return
		}
		left--
		fmt.Println(waiter, "sells croquetas")
		mu.Unlock()
	}
	wg.Add(3)
	go sell("Ana", 0)
	go sell("Luis", 1)
	go sell("Marta", 2)
	wg.Wait()
	fmt.Println("left:", left)
}
