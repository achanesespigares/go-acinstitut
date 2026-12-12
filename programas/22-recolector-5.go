package main

import (
	"fmt"
	"runtime"
	"slices"
)

var recogido = make(chan int, 1)

func avisar(n int) {
	recogido <- n
}

func main() {
	grande := make([]int, 1000)
	runtime.AddCleanup(&grande[0], avisar, len(grande))
	pequeno := grande[:3]
	grande = nil
	runtime.GC()
	pequeno = slices.Clone(pequeno)
	runtime.GC()
	n := <-recogido
	fmt.Println("recogido un array de", n, "y queda", len(pequeno))
}
