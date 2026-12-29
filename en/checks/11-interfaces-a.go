package main

import "fmt"

type Billable interface {
	Price() int
}

type Dish struct {
	Name  string
	Euros int
}

func (p Dish) Price() int {
	return p.Euros
}

type Drink struct {
	Name  string
	Euros int
	Large bool
}

func (b Drink) Price() int {
	if b.Large {
		return b.Euros + 1
	}
	return b.Euros
}

func (b Drink) String() string {
	if b.Large {
		return b.Name + " (large)"
	}
	return b.Name
}

type Dessert struct {
	Name  string
	Euros int
}

func (p Dessert) Price() int {
	return p.Euros
}

func total(bill []Billable) int {
	sum := 0
	for _, c := range bill {
		sum += c.Price()
	}
	return sum
}

func isDrink(c Billable) bool {
	_, ok := c.(Drink)
	return ok
}

type SetMenu struct {
	Euros int
}

func (m *SetMenu) Price() int {
	return m.Euros
}

var _ Billable = Dish{}

func main() {
	// exercise 1
	bill := []Billable{Dish{"tortilla", 8}, Drink{"beer", 2, true}, Dessert{"flan", 4}}
	fmt.Println(total(bill))
	// exercise 2
	bill = bill[:2]
	fmt.Println(len(bill), bill[1].Price())
	// exercise 4
	fmt.Println(Drink{"beer", 2, true})
	fmt.Println(Drink{"beer", 2, false})
	// exercise 5
	fmt.Println(isDrink(bill[0]), isDrink(bill[1]))
	// exercise 6 (and section 4, fixed)
	var c Billable = &SetMenu{12}
	fmt.Println(c.Price())
}
