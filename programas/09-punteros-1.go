package main

import "fmt"

func main() {
	raciones := 5
	p := &raciones
	*p = 8
	fmt.Println(raciones, *p)
}
