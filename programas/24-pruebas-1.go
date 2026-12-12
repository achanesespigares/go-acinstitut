package main

import "testing"

func Propina(cuenta int) int {
	return cuenta / 10
}

func TestPropina(t *testing.T) {
	got := Propina(80)
	if got != 8 {
		t.Errorf("Propina(80) = %d; quiero 8", got)
	}
}
