package main

import "fmt"

func main() {
	cafe := 1.1
	fmt.Println(cafe * 3)
	cent := 110
	total := cent * 3
	fmt.Println(total/100, "euros y", total%100, "céntimos")
}
