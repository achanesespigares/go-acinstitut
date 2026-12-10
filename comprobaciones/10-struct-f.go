package main

import "fmt"

type Mesa struct {
	Numero     int
	Comensales int
}

func (m *Mesa) Sentar(n int) {
	m.Comensales += n
}

type Terraza struct {
	Mesa
	Estufa bool
}

func main() {
	t := Terraza{Mesa{9, 2}, true}
	t.Sentar(2)
	fmt.Println(t.Comensales, t)
}
