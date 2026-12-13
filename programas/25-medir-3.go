package main

import "fmt"

func main() {
	carta := []string{"sopa", "guiso", "flan", "café", "vino"}
	var platos []string
	for _, p := range carta {
		platos = append(platos, p)
	}
	fmt.Println(len(platos), cap(platos))
}
