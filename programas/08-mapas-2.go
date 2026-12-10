package main

import "fmt"

func main() {
	pedidos := map[string]int{"bravas": 3, "sopa": 0}
	n := pedidos["tortilla"]
	t, hayTortilla := pedidos["tortilla"]
	s, haySopa := pedidos["sopa"]
	fmt.Println(n, t, hayTortilla, s, haySopa)
}
