package main

import "testing"

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func TestPropina(t *testing.T) {
	casos := []struct {
		nombre string
		cuenta int
		quiero int
	}{
		{"redonda", 80, 8},
		{"con picos", 95, 10},
		{"cero", 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := Propina(c.cuenta)
			if got != c.quiero {
				t.Errorf("Propina(%d) = %d; quiero %d", c.cuenta, got, c.quiero)
			}
		})
	}
}
