package main

import "fmt"

func main() {
	var a int
	var b string
	var c bool
	fmt.Println(a, b, c)
	fmt.Printf("%T %T %T %T\n", 7, 7.0, "7", 7 > 5)
}
