package main

import (
	"fmt"
	"math/big"
)

func main() {
	n := 1
	for i := 1; i <= 21; i++ {
		n *= i
		if i >= 20 {
			fmt.Println(i, n)
		}
	}
	f := big.NewInt(1)
	f.MulRange(1, 30)
	fmt.Println(f)
	f.MulRange(1, 21)
	fmt.Println(f)
}
