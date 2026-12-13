package main

import "fmt"

type Estado int

const (
	Pedido Estado = iota
	EnCocina
	Servido
)

func (e Estado) String() string {
	switch e {
	case Pedido:
		return "pedido"
	case EnCocina:
		return "en cocina"
	}
	return fmt.Sprintf("Estado(%d)", int(e))
}

func main() {
	for _, e := range []Estado{Pedido, EnCocina, Servido} {
		fmt.Println(int(e), e)
	}
}
