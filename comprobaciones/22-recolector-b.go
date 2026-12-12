package main

import (
	"fmt"
	"runtime"
	"slices"
	"time"
	"weak"
)

type Comanda struct {
	Mesa  int
	Plato string
}

var recogido = make(chan int, 1)

func avisar(n int) {
	recogido <- n
}

// ¿se recoge en menos de un segundo?
func seRecoge() bool {
	runtime.GC()
	select {
	case <-recogido:
		return true
	case <-time.After(time.Second):
		return false
	}
}

func main() {
	// ejercicio 5: una copia con append también suelta el array grande
	grande := make([]int, 1000)
	runtime.AddCleanup(&grande[0], avisar, len(grande))
	pequeno := grande[:3]
	grande = nil
	pequeno = append([]int(nil), pequeno...)
	fmt.Println("ejercicio 5, recogido:", seRecoge(), len(pequeno))

	// el mismo, pero recortando: el array sigue vivo
	otro := make([]int, 1000)
	runtime.AddCleanup(&otro[0], avisar, len(otro))
	corto := otro[:3]
	otro = nil
	corto = corto[:2]
	fmt.Println("recortando, recogido:", seRecoge(), len(corto))
	runtime.KeepAlive(corto)

	// ejercicio 6
	primeros := func(xs []int, n int) []int { return slices.Clone(xs[:n]) }
	fmt.Println(primeros([]int{4, 7, 9, 1}, 2))

	// ejercicio 7: un puntero débil no retiene
	p := &Comanda{4, "caldo"}
	w := weak.Make(p)
	fmt.Println("con p:", w.Value() != nil)
	p = nil
	runtime.GC()
	fmt.Println("sin p, tras el recolector:", w.Value() == nil)
}
