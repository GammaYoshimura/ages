package rng_test

import (
	"testing"

	"edades/core/rng"
)

func TestRNGVectores(t *testing.T) {
	// Primer bloque de salida de pcg32-demo con semilla 42 y flujo 54.
	want := [...]uint32{0xa15c02b7, 0x7b47f409, 0xba1d3330, 0x83d2f293, 0xbfa4784b, 0xcbed606e}
	generator := rng.New(42)
	for index, expected := range want {
		if got := generator.Uint32(); got != expected {
			t.Errorf("valor %d = %#08x, se esperaba %#08x", index, got, expected)
		}
	}
}
