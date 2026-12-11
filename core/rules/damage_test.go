package rules_test

import (
	"testing"

	"edades/core/rules"
)

func TestCalculateBaseDamageAppliesAdvantageAndTerrain(t *testing.T) {
	if got := rules.CalculateBaseDamage(6, 1.5, 0.25); got != 6 {
		t.Fatalf("daño base con ventaja y terreno = %d, se esperaba 6", got)
	}
	if got := rules.CalculateBaseDamage(6, 1.5, 0); got != 9 {
		t.Fatalf("daño base sin defensa = %d, se esperaba 9", got)
	}
	if got := rules.CalculateBaseDamage(6, 1.5, 1); got != 0 {
		t.Fatalf("daño base con defensa total = %d, se esperaba 0", got)
	}
}

func TestCalculateBaseDamageNeverGoesBelowZero(t *testing.T) {
}
