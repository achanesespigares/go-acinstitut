package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("4z")
	if err != nil {
		fmt.Println("no es un número:", err)
		return
	}
	fmt.Println(n * 2)
}
