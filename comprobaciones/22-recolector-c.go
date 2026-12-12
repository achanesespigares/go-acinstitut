package main

import "runtime"

type Comanda struct {
	Mesa  int
	Plato string
}

func avisar(c *Comanda) {}

// ejercicio 4: la limpieza recibe la misma comanda que vigila
func main() {
	p := &Comanda{4, "caldo"}
	runtime.AddCleanup(p, avisar, p)
}
