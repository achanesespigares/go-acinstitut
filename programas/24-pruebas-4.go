package main

import (
	"strconv"
	"testing"
)

func Mesa(s string) (int, error) {
	return strconv.Atoi(s)
}

func TestMesa(t *testing.T) {
	defer func() {
		t.Log("recojo la mesa")
	}()
	n, err := Mesa("4z")
	if err != nil {
		t.Fatalf("Mesa(%q): %v", "4z", err)
	}
	if n != 4 {
		t.Errorf("Mesa(%q) = %d; quiero 4", "4z", n)
	}
}
