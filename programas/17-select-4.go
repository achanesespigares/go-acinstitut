package main

import (
	"fmt"
	"time"
)

func cocina(platos chan string, cierre chan bool) {
	for _, p := range []string{"caldo", "pan"} {
		time.Sleep(time.Second)
		platos <- p
	}
	time.Sleep(time.Second)
	close(cierre)
}

func main() {
	platos := make(chan string)
	cierre := make(chan bool)
	go cocina(platos, cierre)
	for {
		select {
		case p := <-platos:
			fmt.Println("sale", p)
		case <-cierre:
			fmt.Println("cocina cerrada")
			return
		}
	}
}
