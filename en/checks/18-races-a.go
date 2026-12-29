package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Notebook struct {
	mu     sync.Mutex
	orders map[string]int
}

func (l *Notebook) WriteDown(dish string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.orders[dish]++
}

// exercise 3
func (l *Notebook) HowMany(dish string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.orders[dish]
}

// exercise 4
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) AddOne() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// exercise 8
func reserve(left *atomic.Int64) bool {
	for {
		q := left.Load()
		if q == 0 {
			return false
		}
		if left.CompareAndSwap(q, q-1) {
			return true
		}
	}
}

func main() {
	// exercise 1: Luis arrives after 3 seconds
	left := 1
	var wg sync.WaitGroup
	sell := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		if left > 0 {
			time.Sleep(2 * time.Second)
			left--
			fmt.Println(waiter, "sells croquetas")
		}
	}
	wg.Add(2)
	go sell("Ana", 0)
	go sell("Luis", 3)
	wg.Wait()
	fmt.Println("left:", left)

	// exercise 2: the lock, with defer
	left = 1
	var mu sync.Mutex
	sell2 := func(waiter string, arrives int) {
		defer wg.Done()
		time.Sleep(time.Duration(arrives) * time.Second)
		mu.Lock()
		defer mu.Unlock()
		if left == 0 {
			fmt.Println(waiter, "can't: none left")
			return
		}
		left--
		fmt.Println(waiter, "sells croquetas")
	}
	wg.Add(3)
	go sell2("Ana", 0)
	go sell2("Luis", 1)
	go sell2("Marta", 2)
	wg.Wait()
	fmt.Println("left:", left)

	// exercise 3
	notebook := &Notebook{orders: map[string]int{}}
	for _, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() { notebook.WriteDown(p) })
	}
	wg.Wait()
	fmt.Println(notebook.HowMany("bravas"), notebook.HowMany("octopus"))

	// exercise 4, and the same with atomic: 1000 goroutines
	var c Counter
	var served atomic.Int64
	for range 1000 {
		wg.Go(func() {
			c.AddOne()
			served.Add(1)
		})
	}
	wg.Wait()
	fmt.Println(c.n, served.Load())

	// exercise 7: both of them, in the same order
	var knife, board sync.Mutex
	var cutting atomic.Int64
	prepare := func() {
		defer wg.Done()
		knife.Lock()
		time.Sleep(time.Second)
		board.Lock()
		cutting.Add(1)
		board.Unlock()
		knife.Unlock()
	}
	wg.Add(2)
	go prepare()
	go prepare()
	wg.Wait()
	fmt.Println("cutting the bread:", cutting.Load())

	// exercise 8: 3 servings left, 5 wanted
	var servings, sold atomic.Int64
	servings.Store(3)
	for range 5 {
		wg.Go(func() {
			if reserve(&servings) {
				sold.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Println("sold:", sold.Load(), "left:", servings.Load())
}
