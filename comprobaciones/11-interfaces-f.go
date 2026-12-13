// Capítulo 11, apartado 6: las opciones numeradas con iota. Un Estado sigue siendo un número: Estado(7)
// compila, y el switch sin el caso Servido también. go vet no dice nada (en el .ordenes).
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
	for _, e := range []Estado{Pedido, EnCocina, Servido, Estado(7)} {
		fmt.Println(int(e), e)
	}
	fmt.Printf("%T %v %d\n", Servido, Servido == 2, Servido+1)
}
