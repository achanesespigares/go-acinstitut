package main

import (
	"fmt"
	"strconv"
)

func main() {
	order := []string{"2", "two", "3"}
	for _, s := range order {
		if n, err := strconv.Atoi(s); err != nil {
			fmt.Println("skipping", s)
		} else {
			fmt.Println(n)
		}
	}
	fmt.Println(n)
}
