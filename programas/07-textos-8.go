package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	tapa := "gambas 🍤"
	fmt.Println(len(tapa), utf8.RuneCountInString(tapa))
}
