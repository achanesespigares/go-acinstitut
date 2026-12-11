package main

import "fmt"

// apartado 6: con los dos listos, mil veces; cada uno sale más o menos la mitad
func main() {
	caliente := make(chan string, 1)
	fria := make(chan string, 1)
	n := map[string]int{}
	for range 1000 {
		caliente <- "caldo"
		fria <- "ensalada"
		select {
		case p := <-caliente:
			n[p]++
			<-fria
		case p := <-fria:
			n[p]++
			<-caliente
		}
	}
	fmt.Println(n["caldo"] > 400, n["ensalada"] > 400, n["caldo"]+n["ensalada"])
}
