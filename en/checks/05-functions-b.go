package main

import "fmt"

func count(n int) int {
	return count(n + 1)
}

func main() {
	fmt.Println(count(1))
}
