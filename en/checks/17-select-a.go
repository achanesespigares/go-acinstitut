package main

import (
	"fmt"
	"time"
)

func cook(dish string, seconds int, window chan string) {
	time.Sleep(time.Duration(seconds) * time.Second)
	window <- dish
}

func pickUp(urgent, normal chan string) string {
	select {
	case p := <-urgent:
		return p
	default:
	}
	select {
	case p := <-urgent:
		return p
	case p := <-normal:
		return p
	}
}

func main() {
	// exercise 1
	hot, cold, desserts := make(chan string), make(chan string), make(chan string)
	go cook("broth", 2, hot)
	go cook("salad", 1, cold)
	go cook("flan", 3, desserts)
	for range 3 {
		select {
		case p := <-hot:
			fmt.Println("from the hot kitchen:", p)
		case p := <-cold:
			fmt.Println("from the cold kitchen:", p)
		case p := <-desserts:
			fmt.Println("from desserts:", p)
		}
	}

	// exercises 2 and 3: the 1-second broth, and with one slot
	c := make(chan string, 1)
	go cook("broth", 1, c)
	select {
	case p := <-c:
		fmt.Println("serving", p)
	case <-time.After(3 * time.Second):
		fmt.Println("the broth is taking too long: I'll serve bread")
	}

	// exercise 4
	shelf := make(chan string, 1)
	for _, p := range []string{"broth", "bread"} {
		select {
		case shelf <- p:
			fmt.Println("putting down", p)
		default:
			fmt.Println("the shelf is full:", p, "waits")
		}
	}

	// exercise 5
	dishes := make(chan string)
	go func() {
		for {
			time.Sleep(time.Second)
			dishes <- "dish"
		}
	}()
	limit := time.After(3500 * time.Millisecond)
	n := 0
count:
	for {
		select {
		case <-dishes:
			n++
		case <-limit:
			fmt.Println(n)
			break count
		}
	}

	// exercise 8: with both ready, always urgent
	urgent, normal := make(chan string, 1), make(chan string, 1)
	all := true
	for range 100 {
		urgent <- "urgent"
		normal <- "normal"
		all = all && pickUp(urgent, normal) == "urgent"
		<-normal
	}
	fmt.Println(all)
}
