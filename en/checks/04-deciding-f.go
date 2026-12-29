package main

import "fmt"

func main() {
	if remainder := 17 % 5; remainder != 0 {
		fmt.Println("Left over:", remainder)
	}
outer:
	for i := range 3 {
		for j := range 3 {
			if i*j == 2 {
				fmt.Println("out with", i, j)
				break outer
			}
		}
	}
	for i := range 3 {
		switch i {
		case 1:
			break
		}
		fmt.Println("the loop goes on", i)
	}
	// looping with a uint8 that never goes past 255: it's stopped by hand, after 1000
	passes := 0
	for i := uint8(0); i <= 255; i++ {
		passes++
		if passes == 1000 {
			break
		}
	}
	fmt.Println(passes)
	people := 2
	if people <= 6 {
		fmt.Println("To a table")
	} else if people <= 2 {
		fmt.Println("To the bar")
	}
}
