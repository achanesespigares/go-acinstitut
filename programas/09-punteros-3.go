package main

import "fmt"

func intercambiar(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	cocina, sala := 3, 5
	intercambiar(&cocina, &sala)
	fmt.Println(cocina, sala)
}
