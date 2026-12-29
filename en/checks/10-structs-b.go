package main

import "fmt"

type Table struct {
	Number int
	Diners int
}

func main() {
	tables := map[int]Table{1: {1, 4}}
	tables[1].Diners = 2
	fmt.Println(tables)
}
