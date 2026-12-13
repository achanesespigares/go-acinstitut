package main

import "testing"

func Propina(cuenta int) int {
	return (cuenta + 5) / 10
}

func BenchmarkPropina(b *testing.B) {
	cuenta := 95
	for i := 0; i < b.N; i++ {
		Propina(cuenta)
	}
}
