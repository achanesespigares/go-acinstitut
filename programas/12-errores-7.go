package main

import "fmt"

func cobrar(mesas []int, i int) (total int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("no se pudo cobrar: %v", r)
		}
	}()
	return mesas[i] * 2, nil
}

func main() {
	fmt.Println(cobrar([]int{10, 20}, 5))
}
