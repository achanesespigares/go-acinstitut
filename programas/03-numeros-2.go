package main

import "fmt"

func main() {
	euros := 10
	personas := 4
	tarde := float64(euros / personas)
	antes := float64(euros) / float64(personas)
	fmt.Println(tarde, antes)
}
