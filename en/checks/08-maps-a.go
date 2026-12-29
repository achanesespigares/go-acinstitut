package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	// exercise 1: counting letters
	letters := map[rune]int{}
	for _, r := range "patatas" {
		letters[r]++
	}
	fmt.Println(letters['a'], letters['t'], len(letters))
	// exercise 2
	stock := map[string]int{"bread": 3}
	stock["bread"]--
	stock["wine"]--
	fmt.Println(stock, len(stock))
	// exercise 3: the other way around
	price := map[string]int{"bravas": 6, "soup": 5}
	dish := map[int]string{}
	for p, e := range price {
		dish[e] = p
	}
	fmt.Println(dish)
	// exercise 4: the most ordered
	orders := map[string]int{"bravas": 3, "soup": 1, "croquetas": 2}
	best, times := "", 0
	for p, n := range orders {
		if n > times {
			best, times = p, n
		}
	}
	fmt.Println(best, times)
	// exercise 5: words
	count := map[string]int{}
	for _, w := range strings.Fields("one of bravas and one of croquetas") {
		count[w]++
	}
	fmt.Println(count)
	// exercise 6: the menu in order
	for _, p := range slices.Sorted(maps.Keys(price)) {
		fmt.Println(p, price[p])
	}
	// exercise 7: a set
	seen := map[string]bool{}
	for _, w := range []string{"soup", "flan", "soup"} {
		seen[w] = true
	}
	fmt.Println(len(seen), seen["soup"], seen["bread"])
	// random order: how many times each dish comes first in 1000 loops
	first := map[string]int{}
	for range 1000 {
		for p := range orders {
			first[p]++
			break
		}
	}
	fmt.Println(len(first))
}
