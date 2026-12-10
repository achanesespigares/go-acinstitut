package main

import (
	"fmt"
	"math"
)

func main() {
	precio := 7.99
	fmt.Println(int(precio), int(-precio), math.Round(precio))
	fmt.Println(uint8(math.MaxUint8), int64(math.MaxInt64), int64(math.MinInt64))
}
