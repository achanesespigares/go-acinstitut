package main

import (
	"errors"
	"fmt"
	"strconv"
)

type SoldOut struct {
	Dish   string
	Left   int
	Wanted int
}

func (e *SoldOut) Error() string {
	return "we only have " + strconv.Itoa(e.Left) + " " + e.Dish
}

func charge(tables []int, i int) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("couldn't charge: %v", r)
		}
	}()
	return tables[i] * 2, nil
}

var ErrNotOnMenu = errors.New("not on the menu")

func main() {
	// exercise 7
	e1 := fmt.Errorf("table 4: %w", &SoldOut{"croquetas", 3, 5})
	e2 := fmt.Errorf("Saturday: %w", e1)
	var so *SoldOut
	fmt.Println(errors.As(e2, &so), e2)
	// exercise 8
	fmt.Println(charge([]int{10, 20}, 1))
	// section 4, with %v instead of %w
	e3 := fmt.Errorf("%s: %v", "octopus", ErrNotOnMenu)
	fmt.Println(e3, errors.Is(e3, ErrNotOnMenu))
}
