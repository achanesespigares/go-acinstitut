package main

import (
	"context"
	"fmt"
)

func main() {
	servicio, cerrar := context.WithCancel(context.Background())
	mesa4, irse := context.WithCancel(servicio)
	mesa7, irse7 := context.WithCancel(servicio)
	defer irse7()
	irse()
	fmt.Println(servicio.Err(), mesa4.Err(), mesa7.Err())
	cerrar()
	fmt.Println(servicio.Err(), mesa4.Err(), mesa7.Err())
}
