package main

import "fmt"

func precio(carta map[string]int, plato string) (int, error) {
	p, ok := carta[plato]
	if !ok {
		return 0, fmt.Errorf("no hay %s en la carta", plato)
	}
	return p, nil
}

func main() {
	carta := map[string]int{"tortilla": 8, "bravas": 6}
	for _, plato := range []string{"bravas", "pulpo"} {
		p, err := precio(carta, plato)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println(plato, p)
	}
}
