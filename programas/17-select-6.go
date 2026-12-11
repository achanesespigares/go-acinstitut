package main

import "fmt"

func main() {
	caliente := make(chan string, 1)
	fria := make(chan string, 1)
	caliente <- "caldo"
	fria <- "ensalada"
	select {
	case <-caliente:
	case <-fria:
	}
	fmt.Println("en las repisas queda", len(caliente)+len(fria))
}
