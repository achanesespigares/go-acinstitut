package main

import (
	"fmt"
	"runtime"
)

// GOMAXPROCS, by default, is the number of cores (if there is no CPU limit in the container)
func main() {
	fmt.Println("as many burners as cores:", runtime.GOMAXPROCS(0) == runtime.NumCPU())
}
