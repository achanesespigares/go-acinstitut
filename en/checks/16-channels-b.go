package main

import "fmt"

// exercise 3: section 5 without close
func kitchen(dishes chan string) {
	for _, p := range []string{"broth", "bread"} {
		dishes <- p
	}
}

func main() {
	dishes := make(chan string)
	go kitchen(dishes)
	for p := range dishes {
		fmt.Println("serving", p)
	}
}
