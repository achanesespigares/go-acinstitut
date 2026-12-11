package main

import (
	"fmt"
	"runtime"
)

// GOMAXPROCS, por defecto, es el número de núcleos (si no hay un límite de CPU en el contenedor)
func main() {
	fmt.Println("tantos fogones como núcleos:", runtime.GOMAXPROCS(0) == runtime.NumCPU())
}
