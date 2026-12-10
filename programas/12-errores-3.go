package main

import (
	"fmt"
	"strconv"
)

type Agotado struct {
	Plato  string
	Quedan int
	Pide   int
}

func (e *Agotado) Error() string {
	return "solo quedan " + strconv.Itoa(e.Quedan) + " de " + e.Plato
}

func servir(plato string, quedan, pide int) error {
	if pide > quedan {
		return &Agotado{plato, quedan, pide}
	}
	return nil
}

func main() {
	err := servir("croquetas", 3, 5)
	fmt.Println(err)
}
