package main

import (
	"fmt"
	"strconv"
)

func main() {
	pedido := []string{"2", "dos", "3"}
	total := 0
	for _, s := range pedido {
		if n, err := strconv.Atoi(s); err != nil {
			fmt.Println("salto", s)
		} else {
			total += n
		}
	}
	fmt.Println(total)
}
