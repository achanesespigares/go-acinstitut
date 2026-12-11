package main

import (
	"fmt"
	"time"
)

func cocinar(platos []string, segundos int, ventanilla chan string) {
	for _, p := range platos {
		time.Sleep(time.Duration(segundos) * time.Second)
		ventanilla <- p
	}
	close(ventanilla)
}

func main() {
	caliente := make(chan string)
	fria := make(chan string)
	go cocinar([]string{"caldo", "guiso"}, 2, caliente)
	go cocinar([]string{"ensalada"}, 3, fria)
	for caliente != nil || fria != nil {
		select {
		case p, ok := <-caliente:
			if !ok {
				caliente = nil
				continue
			}
			fmt.Println("caliente:", p)
		case p, ok := <-fria:
			if !ok {
				fria = nil
				continue
			}
			fmt.Println("fría:", p)
		}
	}
	fmt.Println("las dos cocinas han acabado")
}
