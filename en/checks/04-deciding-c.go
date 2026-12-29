package main

import "fmt"

func main() {
	n := 6
	for n != 1 {
		fmt.Println(n)
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
	}
	fmt.Println(n)
	steps := 0
	for n = 27; n != 1; steps++ {
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
	}
	fmt.Println(steps)
}
