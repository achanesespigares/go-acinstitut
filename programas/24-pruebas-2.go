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
	got = Propina(95)
	if got != 10 {
		t.Errorf("Propina(95) = %d; quiero 10", got)
	}
	got = Propina(0)
	if got != 0 {
		t.Errorf("Propina(0) = %d; quiero 0", got)
	}
}
