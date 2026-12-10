package main

import "fmt"

func main() {
	mesa := 1
	{
		mesa := 2
		mesa = mesa * 10
	}
	fmt.Println(mesa)
}
