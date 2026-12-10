package main

import "fmt"

func main() {
	carta := map[string]int{"bravas": 6, "sopa": 5, "flan": 4}
	carta["sopa"] = 6
	delete(carta, "flan")
	fmt.Println(len(carta), carta)
}
