package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNoHay = errors.New("no está en la carta")

func mitad(n int) (int, error) {
	if n%2 != 0 {
		return 0, fmt.Errorf("%d es impar", n)
	}
	return n / 2, nil
}

func suma(a, b string) (int, error) {
	x, err := strconv.Atoi(a)
	if err != nil {
		return 0, err
	}
	y, err := strconv.Atoi(b)
	if err != nil {
		return 0, err
	}
	return x + y, nil
}

type Cerrado struct {
	Hora int
}

func (c Cerrado) Error() string {
	return "cerrado desde las " + strconv.Itoa(c.Hora)
}

func abrir(hora int) error {
	if hora >= 23 {
		return Cerrado{23}
	}
	return nil
}

func main() {
	// ejercicio 1
	fmt.Println(mitad(8))
	fmt.Println(mitad(7))
	// ejercicio 2
	n, err := strconv.Atoi("12")
	fmt.Println(n, err)
	// ejercicio 3
	fmt.Println(errors.New("pulpo") == errors.New("pulpo"))
	// ejercicio 4
	fmt.Println(suma("2", "tres"))
	fmt.Println(suma("2", "3"))
	// ejercicio 5
	e1 := fmt.Errorf("mesa 2: %w", ErrNoHay)
	e2 := fmt.Errorf("mesa 2: %v", ErrNoHay)
	fmt.Println(errors.Is(e1, ErrNoHay), errors.Is(e2, ErrNoHay))
	fmt.Println(e1, "|", e2)
	// ejercicio 6
	fmt.Println(abrir(20), abrir(23))
	// la tabla: Atoi escrito solo, sin recoger nada, compila
	strconv.Atoi("4z")
}
