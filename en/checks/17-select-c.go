package main

import "fmt"

// section 6: with both ready, a thousand times; each one is chosen about half the time
func main() {
	hot := make(chan string, 1)
	cold := make(chan string, 1)
	n := map[string]int{}
	for range 1000 {
		hot <- "broth"
		cold <- "salad"
		select {
		case p := <-hot:
			n[p]++
			<-cold
		case p := <-cold:
			n[p]++
			<-hot
		}
	}
	fmt.Println(n["broth"] > 400, n["salad"] > 400, n["broth"]+n["salad"])
}
