package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrNotOnMenu = errors.New("not on the menu")

func half(n int) (int, error) {
	if n%2 != 0 {
		return 0, fmt.Errorf("%d is odd", n)
	}
	return n / 2, nil
}

func sum(a, b string) (int, error) {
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

type Closed struct {
	Hour int
}

func (c Closed) Error() string {
	return "closed since " + strconv.Itoa(c.Hour)
}

func open(hour int) error {
	if hour >= 23 {
		return Closed{23}
	}
	return nil
}

func main() {
	// exercise 1
	fmt.Println(half(8))
	fmt.Println(half(7))
	// exercise 2
	n, err := strconv.Atoi("12")
	fmt.Println(n, err)
	// exercise 3
	fmt.Println(errors.New("octopus") == errors.New("octopus"))
	// exercise 4
	fmt.Println(sum("2", "three"))
	fmt.Println(sum("2", "3"))
	// exercise 5
	e1 := fmt.Errorf("table 2: %w", ErrNotOnMenu)
	e2 := fmt.Errorf("table 2: %v", ErrNotOnMenu)
	fmt.Println(errors.Is(e1, ErrNotOnMenu), errors.Is(e2, ErrNotOnMenu))
	fmt.Println(e1, "|", e2)
	// exercise 6
	fmt.Println(open(20), open(23))
	// the table: Atoi on its own, without keeping anything, compiles
	strconv.Atoi("4z")
}
