package data_test

import (
	"testing"

	"edades/core/data"
)

func TestLoadCombatFactorRangeFixture(t *testing.T) {
	definitions, err := data.Load(fixtureFS(t))
	if err != nil {
		t.Fatal(err)
	}
	rangeValue := definitions.Combat.RandomFactor
	if rangeValue.Minimum == nil || *rangeValue.Minimum != 0.9 || rangeValue.Maximum == nil || *rangeValue.Maximum != 1.1 {
		t.Fatalf("rango sintético de factor inesperado: %+v", rangeValue)
	}
}
