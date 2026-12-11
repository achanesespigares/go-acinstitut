package main

// apartado 2: cocinero intenta recoger de un canal en el que solo se entrega
func cocinero(patatas <-chan int, peladas chan<- int) {
	for p := range patatas {
		peladas <- p
	}
	<-peladas
}

func main() {}
