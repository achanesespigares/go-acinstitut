package main

import "fmt"

func main() {
	var p *int
	fmt.Println(p == nil)
	*p = 1
	fmt.Println(*p)
}
