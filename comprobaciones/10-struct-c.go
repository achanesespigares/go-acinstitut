package main

import "fmt"

type Mesa struct {
	Numero     int
	Comensales int
}

type Plato struct {
	Nombre string
	Precio int
	Gluten bool
}

func main() {
	// ejercicio 6, primera manera: sacar, cambiar y guardar
	mesas := map[int]Mesa{1: {1, 4}}
	m := mesas[1]
	m.Comensales = 2
	mesas[1] = m
	fmt.Println(mesas)
	// ejercicio 6, segunda manera: guardar direcciones
	otras := map[int]*Mesa{1: {1, 4}}
	otras[1].Comensales = 2
	fmt.Println(*otras[1])
	// apartado 6, las dos maneras
	carta := map[string]Plato{"bravas": {"bravas", 6, false}}
	p := carta["bravas"]
	p.Precio = 7
	carta["bravas"] = p
	fmt.Println(carta)
	punteros := map[string]*Plato{"bravas": {"bravas", 6, false}}
	punteros["bravas"].Precio = 7
	fmt.Println(*punteros["bravas"])
}
