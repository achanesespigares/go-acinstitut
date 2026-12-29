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

// how many units of time f takes, rounded
func rounds(unit time.Duration, f func()) int64 {
	t := time.Now()
	f()
	return int64(time.Since(t).Round(unit) / unit)
}

// section 2 and exercise 1: n potatoes, k cooks, one unit per potato
func peelAll(n, k int, unit time.Duration) {
	potatoes := make(chan int, n)
	for p := range n {
		potatoes <- p
	}
	close(potatoes)
	var wg sync.WaitGroup
	for range k {
		wg.Go(func() {
			for range potatoes {
				time.Sleep(unit)
			}
		})
	}
	wg.Wait()
}

// section 4 and exercise 3: 4 pizzas, h ovens
func bake(h int, unit time.Duration) {
	ovens := make(chan struct{}, h)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			ovens <- struct{}{}
			time.Sleep(unit)
			<-ovens
		})
	}
	wg.Wait()
}

// The math: bring 1, peel 3, chop 2, ten potatoes
func stage(in <-chan int, cost time.Duration) <-chan int {
	out := make(chan int)
	go func() {
		for v := range in {
			time.Sleep(cost)
			out <- v
		}
		close(out)
	}()
	return out
}

// exercise 2
func bring(vegetables ...string) <-chan string {
	out := make(chan string)
	go func() {
		for _, v := range vegetables {
			out <- v
		}
		close(out)
	}()
	return out
}

func add(in <-chan string, what string) <-chan string {
	out := make(chan string)
	go func() {
		for v := range in {
			out <- v + what
		}
		close(out)
	}()
	return out
}

// exercise 6
func count(texts []string) []int {
	n := make([]int, len(texts))
	var wg sync.WaitGroup
	for i, t := range texts {
		wg.Go(func() {
			n[i] = utf8.RuneCountInString(t)
		})
	}
	wg.Wait()
	return n
}

func main() {
	u := 100 * time.Millisecond
	fmt.Println("6 potatoes, 3 cooks:", rounds(u, func() { peelAll(6, 3, u) }))
	fmt.Println("7 potatoes, 3 cooks:", rounds(u, func() { peelAll(7, 3, u) }))
	fmt.Println("6 potatoes, 4 cooks:", rounds(u, func() { peelAll(6, 4, u) }))
	for _, h := range []int{2, 1, 4} {
		fmt.Println("4 pizzas,", h, "ovens:", rounds(u, func() { bake(h, u) }))
	}
	fmt.Println("struct{}{} takes up", unsafe.Sizeof(struct{}{}), "bytes")
	c := 50 * time.Millisecond
	fmt.Println("chain 1-3-2, 10 potatoes:", rounds(c, func() {
		in := make(chan int)
		go func() {
			for p := range 10 {
				in <- p
			}
			close(in)
		}()
		for range stage(stage(stage(in, c), 3*c), 2*c) {
		}
	}))
	for v := range add(add(add(bring("potato", "carrot"), " washed"), " peeled"), " and chopped") {
		fmt.Println(v)
	}
	texts := []string{"café", "pie", "té"}
	fmt.Println(count(texts))
	fmt.Println([]int{len(texts[0]), len(texts[1]), len(texts[2])})
	fmt.Println(strings.Repeat("-", 3), "goroutines alive:", runtime.NumGoroutine())
}
