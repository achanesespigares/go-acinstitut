// Chapter 11, section 6: options numbered with iota. A State is still a number: State(7)
// compiles, and so does the switch without the Served case. go vet says nothing (in the .ordenes file).
package main

import "fmt"

type State int

const (
	Ordered State = iota
	InKitchen
	Served
)

func (e State) String() string {
	switch e {
	case Ordered:
		return "ordered"
	case InKitchen:
		return "in the kitchen"
	}
	return fmt.Sprintf("State(%d)", int(e))
}

func main() {
	for _, e := range []State{Ordered, InKitchen, Served, State(7)} {
		fmt.Println(int(e), e)
	}
	fmt.Printf("%T %v %d\n", Served, Served == 2, Served+1)
}
