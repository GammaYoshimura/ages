package rules_test

import (
	"testing"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rules"
)

func TestEstimateDamageContainsActualDamageFor1000RandomFactors(t *testing.T) {
	minimum, maximum := 0.9, 1.1 // rango sintético, no perteneciente al juego original
	factorRange := data.FloatRange{Minimum: &minimum, Maximum: &maximum}
	bounds, err := rules.EstimateDamage(7, factorRange)
	if err != nil {
		t.Fatal(err)
	}

	state := model.NewState(4421, model.Config{})
	for index := 0; index < 1000; index++ {
		factor, err := rules.RandomDamageFactor(&state, factorRange)
		if err != nil {
			t.Fatal(err)
		}
		damage, err := rules.CalculateDamageWithFactor(7, factor)
		if err != nil {
			t.Fatal(err)
		}
		if damage < bounds.Minimum || damage > bounds.Maximum {
			t.Fatalf("daño real %d fuera de [%d,%d] en repetición %d", damage, bounds.Minimum, bounds.Maximum, index)
		}
	}
}

func TestEstimateDamageRejectsPendingRangeAndNegativeDamage(t *testing.T) {
	if _, err := rules.EstimateDamage(7, data.FloatRange{}); err == nil {
		t.Fatal("se aceptó un rango pendiente")
	}
	minimum, maximum := 0.9, 1.1
	if _, err := rules.EstimateDamage(-1, data.FloatRange{Minimum: &minimum, Maximum: &maximum}); err == nil {
		t.Fatal("se aceptó un daño base negativo")
	}
}
