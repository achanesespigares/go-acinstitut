package main

import "fmt"

func sitio(personas int) string {
	if personas <= 2 {
		return "barra"
	} else if personas <= 6 {
		return "mesa"
	}
}

func main() {
	fmt.Println(sitio(9))
}
