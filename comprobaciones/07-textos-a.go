package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	fmt.Println(len("croqueta"), len("jamón"), "jamón"[3], len("ñ"), len("n"), len("🍤"))
	fmt.Println(utf8.RuneCountInString("albóndigas"), len("albóndigas"))
	fmt.Println(strings.ToUpper("jamón"))
	r := []rune("reconocer")
	pal := true
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			pal = false
		}
	}
	fmt.Println(pal)
	ini := ""
	for _, p := range strings.Fields("patatas bravas con alioli") {
		ini += string([]rune(p)[0])
	}
	fmt.Println(ini)
	suma := 0
	for _, p := range strings.Fields("2 3 5") {
		n, _ := strconv.Atoi(p)
		suma += n
	}
	fmt.Println(suma)
	s := "jamón"
	fmt.Println(s[3:], s[:4], []byte(s[:4]))
	var b strings.Builder
	for range 1000 {
		b.WriteString("x")
	}
	fmt.Println(b.Len())
	fmt.Println(strings.Contains("patatas bravas", "bravas"), strings.Split("a,b,c", ","), len(strings.Split("a,b,c", ",")))
	n, err := strconv.Atoi("tres")
	fmt.Println(n, err)
	fmt.Println(utf8.RuneCountInString("🍤"), []byte("🍤"), []byte("ó"))
	fmt.Println(string(rune(243)), 'ó', "ó" == "ó")
	t := 0
	for i := 1; i <= 1000; i++ {
		t += i
	}
	fmt.Println(t)
}
