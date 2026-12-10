package rng_test

import (
	"math"
	"testing"

	"edades/core/rng"
)

func TestRNGRangos(t *testing.T) {
	generator := rng.New(42)
	var seen [7]bool
	for range 1_000_000 {
		value := generator.IntN(len(seen))
		if value < 0 || value >= len(seen) {
			t.Fatalf("IntN(7) produjo %d", value)
		}
		seen[value] = true
		if got := generator.RangeInt(-5, 5); got < -5 || got >= 5 {
			t.Fatalf("RangeInt(-5, 5) produjo %d", got)
		}
		if got := generator.RangeInt(math.MinInt, 1); got > 0 {
			t.Fatalf("RangeInt(MinInt, 1) produjo %d", got)
		}
	}
	for value, hit := range seen {
		if !hit {
			t.Errorf("IntN(7) nunca produjo %d", value)
		}
	}
	if got := generator.RangeInt(math.MinInt, math.MinInt+1); got != math.MinInt {
		t.Errorf("se esperaba %d en el intervalo de un único valor, se obtuvo %d", math.MinInt, got)
	}
}
