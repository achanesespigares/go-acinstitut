package main

import (
	"fmt"
	"math"
)

func main() {
	price := 7.99
	fmt.Println(int(price), int(-price), math.Round(price))
	fmt.Println(uint8(math.MaxUint8), int64(math.MaxInt64), int64(math.MinInt64))
}
