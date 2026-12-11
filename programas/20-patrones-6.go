package main

import (
	"fmt"
	"strings"
	"sync"
)

func main() {
	comandas := []string{"bravas", "caldo", "flan"}
	listas := make([]string, len(comandas))
	var wg sync.WaitGroup
	for i, c := range comandas {
		wg.Go(func() {
			listas[i] = strings.ToUpper(c)
		})
	}
	wg.Wait()
	fmt.Println(listas)
}
