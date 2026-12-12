package main

import "fmt"

var mesas = 4

func init() {
	fmt.Println("init 1: monto", mesas, "mesas")
}

func init() {
	mesas = mesas * 2
	fmt.Println("init 2: ahora hay", mesas)
}

func main() {
	fmt.Println("main: abro con", mesas, "mesas")
}
