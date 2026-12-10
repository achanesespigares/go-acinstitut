package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	comanda := "3 croquetas"
	partes := strings.Fields(comanda)
	n, _ := strconv.Atoi(partes[0])
	plato := strings.ToUpper(partes[1])
	fmt.Println(n*2, plato)
}
