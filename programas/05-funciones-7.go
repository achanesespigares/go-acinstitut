package main

import "fmt"

func mcd(a, b int) int {
	if b == 0 {
		return a
	}
	return mcd(b, a%b)
}

func main() {
	fmt.Println(mcd(48, 36))
}
