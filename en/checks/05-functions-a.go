package main

import "fmt"

func isEven(n int) bool {
	return n%2 == 0
}

func change(tables int) int {
	tables = tables + 1
	return tables
}

func bill(people, price int) int {
	return people * price
}

func hours(minutes int) (int, int) {
	return minutes / 60, minutes % 60
}

func factorial(n int) int {
	if n == 0 {
		return 1
	}
	return n * factorial(n-1)
}

func closing() {
	defer fmt.Println("1")
	defer fmt.Println("2")
	defer fmt.Println("3")
	fmt.Println("Closing")
}

func main() {
	fmt.Println(isEven(7), isEven(10))
	tables := 4
	change(tables)
	fmt.Println(tables)
	tables = change(tables)
	fmt.Println(tables)
	fmt.Println(bill(4, 15))
	h, m := hours(200)
	fmt.Println(h, m)
	closing()
	fmt.Println(factorial(5))
	for i := range 3 {
		defer fmt.Println(i)
	}
	fmt.Println("Outside the loop")
}
