package main

import "fmt"

func main() {
	table := 1
	{
		table := 2
		table = table * 10
	}
	fmt.Println(table)
}
