package main

import (
	"errors"
	"fmt"
)

var ErrNoHay = errors.New("no está en la carta")

func precio(carta map[string]int, plato string) (int, error) {
	p, ok := carta[plato]
	if !ok {
		return 0, ErrNoHay
	}
	return p, nil
}

func cuenta(carta map[string]int, pedido []string) (int, error) {
	total := 0
	for _, plato := range pedido {
		p, err := precio(carta, plato)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", plato, err)
		}
		total += p
	}
	return total, nil
}

func main() {
	carta := map[string]int{"tortilla": 8, "bravas": 6}
	_, err := cuenta(carta, []string{"bravas", "pulpo"})
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrNoHay))
}
