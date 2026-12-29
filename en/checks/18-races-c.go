package main

import (
	"fmt"
	"sync"
	"time"
)

// the notebook without a lock: three goroutines write to the same map, one every tenth of a second.
// Without -race it works; with -race, even though they never write at the same time, you can see that nothing orders them
func main() {
	orders := map[string]int{}
	var wg sync.WaitGroup
	for i, p := range []string{"bravas", "croquetas", "bravas"} {
		wg.Go(func() {
			time.Sleep(time.Duration(i) * 100 * time.Millisecond)
			orders[p]++
		})
	}
	wg.Wait()
	fmt.Println(orders["bravas"], orders["croquetas"])
}
