package main

import "fmt"

func main() {
	carta := []string{"sopa", "guiso", "flan", "café", "vino"}
	platos := make([]string, 0, len(carta))
	for _, p := range carta {
		platos = append(platos, p)
	}
	fmt.Println(len(platos), cap(platos))
}
