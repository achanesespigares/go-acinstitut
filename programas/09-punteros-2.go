package main

import "fmt"

func doblar(p *int) {
	*p = *p * 2
}

func main() {
	raciones := 5
	doblar(&raciones)
	fmt.Println(raciones)
}
