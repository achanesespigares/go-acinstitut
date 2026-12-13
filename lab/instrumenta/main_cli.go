//go:build !js

// En el ordenador (pruebas y comprobaciones): lee el programa de la entrada y escribe el
// instrumentado en la salida.
package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	src, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out, err := Instrumenta(string(src))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(out)
}
