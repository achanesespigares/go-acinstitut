package main

import (
	"errors"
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

func main() {
	err := fmt.Errorf("mesa 4: %w", &Agotado{"croquetas", 3, 5})
	var ag *Agotado
	if errors.As(err, &ag) {
		fmt.Println("faltan", ag.Pide-ag.Quedan, ag.Plato)
	}
}
