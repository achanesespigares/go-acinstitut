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

func cobrar(mesas []int, i int) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("no se pudo cobrar: %v", r)
		}
	}()
	return mesas[i] * 2, nil
}

var ErrNoHay = errors.New("no está en la carta")

func main() {
	// ejercicio 7
	e1 := fmt.Errorf("mesa 4: %w", &Agotado{"croquetas", 3, 5})
	e2 := fmt.Errorf("sábado: %w", e1)
	var ag *Agotado
	fmt.Println(errors.As(e2, &ag), e2)
	// ejercicio 8
	fmt.Println(cobrar([]int{10, 20}, 1))
	// apartado 4, con %v en lugar de %w
	e3 := fmt.Errorf("%s: %v", "pulpo", ErrNoHay)
	fmt.Println(e3, errors.Is(e3, ErrNoHay))
}
