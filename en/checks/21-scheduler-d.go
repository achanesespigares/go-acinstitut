package main

import (
	"fmt"
	"runtime"
	"sync"
)

// what happens is written down in a channel (without printing to the terminal, which is a system call
// and can give up the burner), and main prints it at the end
var journal = make(chan string, 20)

func cook(dish string, wg *sync.WaitGroup) {
	defer wg.Done()
	journal <- "ready: " + dish
}

func stir(dish string, wg *sync.WaitGroup) {
	defer wg.Done()
	for turn := 1; turn <= 2; turn++ {
		journal <- fmt.Sprint(dish, " ", turn)
	}
}

func kitchen(orders chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	p := <-orders
	journal <- "cooking " + p
}

func clean(wg *sync.WaitGroup) {
	defer wg.Done()
	journal <- "bar clean"
}

func flush(title string) {
	fmt.Println("--", title)
	for len(journal) > 0 {
		fmt.Println(<-journal)
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	// right after changing GOMAXPROCS, once in a blue moon, main gives up the burner once: this way it
	// gives it up now, with the queue empty, and what comes next is always in the same order
	runtime.Gosched()
	var wg sync.WaitGroup
	wg.Add(4)
	for _, p := range []string{"broth", "stew", "bread", "dessert"} {
		go cook(p, &wg)
	}
	wg.Wait()
	flush("exercise 1: four tickets")
	wg.Add(2)
	go stir("broth", &wg)
	go stir("stew", &wg)
	wg.Wait()
	flush("exercise 2: without Gosched")
	orders := make(chan string, 1)
	wg.Add(2)
	go kitchen(orders, &wg)
	go clean(&wg)
	orders <- "broth"
	journal <- "order delivered"
	wg.Wait()
	flush("exercise 7: the channel with one slot")
}
