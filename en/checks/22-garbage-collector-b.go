package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
	"weak"
)

type Ticket struct {
	Table int
	Dish  string
}

var collected = make(chan int, 1)

func notify(n int) {
	collected <- n
}

// is it collected in less than a second?
func isCollected() bool {
	runtime.GC()
	select {
	case <-collected:
		return true
	case <-time.After(time.Second):
		return false
	}
}

func main() {
	// exercise 5: a copy with append also lets go of the big array
	big := make([]int, 1000)
	runtime.AddCleanup(&big[0], notify, len(big))
	small := big[:3]
	big = nil
	small = append([]int(nil), small...)
	fmt.Println("exercise 5, collected:", isCollected(), len(small))

	// the same one, but trimming: the array is still alive
	other := make([]int, 1000)
	runtime.AddCleanup(&other[0], notify, len(other))
	short := other[:3]
	other = nil
	short = short[:2]
	fmt.Println("trimming, collected:", isCollected(), len(short))
	runtime.KeepAlive(short)

	// exercise 6
	firstFew := func(xs []int, n int) []int { return slices.Clone(xs[:n]) }
	fmt.Println(firstFew([]int{4, 7, 9, 1}, 2))

	// exercise 7: a weak pointer doesn't hold on to anything
	p := &Ticket{4, "broth"}
	w := weak.Make(p)
	fmt.Println("with p:", w.Value() != nil)
	p = nil
	runtime.GC()
	fmt.Println("without p, after the collector:", w.Value() == nil)
}
