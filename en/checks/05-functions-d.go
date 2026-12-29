package main

import "fmt"

func split(r, p int) (tables, leftOver int) {
	fmt.Println(tables, leftOver)
	tables, leftOver = r/p, r%p
	return
}

func seat(people int) string {
	if people <= 2 {
		return "bar"
	} else if people <= 6 {
		return "table"
	} else {
		return "back room"
	}
}

func double(servings int) int {
	return servings * 2
}

func main() {
	fmt.Println(split(10, 3))
	split(1, 1)
	fmt.Println(seat(9))
	servings := 5
	servings = double(servings)
	fmt.Println(servings)
}
