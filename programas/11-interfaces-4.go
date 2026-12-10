package main

import "fmt"

type Cobrable interface {
	Precio() int
}

type Menu struct {
	Euros int
}

func (m *Menu) Precio() int {
	return m.Euros
}

func main() {
	var c Cobrable = Menu{12}
	fmt.Println(c.Precio())
}
