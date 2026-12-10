package main

import (
	"encoding/json"
	"fmt"
)

type Plato struct {
	Nombre string `json:"nombre"`
	Precio int    `json:"precio"`
	Gluten bool   `json:"-"`
}

type Bebida struct {
	Nombre string `json:"nombre"`
	precio int
}

func main() {
	tortilla := Plato{Nombre: "tortilla", Precio: 8}
	b, _ := json.Marshal(tortilla)
	fmt.Println(string(b))
	c, _ := json.Marshal(Bebida{"agua", 2})
	fmt.Println(string(c))
}
