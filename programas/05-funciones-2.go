package main

import "fmt"

func doblar(raciones int) {
	raciones = raciones * 2
}

func main() {
	raciones := 5
	doblar(raciones)
	fmt.Println(raciones)
}
