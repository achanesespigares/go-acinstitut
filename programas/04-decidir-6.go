package main

import "fmt"

func main() {
	raciones := 10
	mesas := 0
	for raciones >= 3 {
		raciones -= 3
		mesas++
	}
	fmt.Println(mesas, "mesas, y sobran", raciones)
}
