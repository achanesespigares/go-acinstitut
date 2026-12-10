package main

import "fmt"

type Mesa struct {
	Numero     int
	Comensales int
}

func main() {
	mesas := map[int]Mesa{1: {1, 4}}
	mesas[1].Comensales = 2
	fmt.Println(mesas)
}
