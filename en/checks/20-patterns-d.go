package main

// section 2: cook tries to receive from a channel that is only for sending
func cook(potatoes <-chan int, peeled chan<- int) {
	for p := range potatoes {
		peeled <- p
	}
	<-peeled
}

func main() {}
