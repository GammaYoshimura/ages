package rules_test

import (
	"testing"

	"edades/core/data"
	"edades/core/model"
	"edades/core/rng"
	"edades/core/rules"
)

func TestRandomDamageFactorUsesRangeAndAdvancesSeededRNG(t *testing.T) {
	minimum, maximum := 0.9, 1.1 // rango sintético, no perteneciente al juego original
	factorRange := data.FloatRange{Minimum: &minimum, Maximum: &maximum}
	state := model.NewState(812, model.Config{})
	control := rng.FromState(state.RNGState)

	factor, err := rules.RandomDamageFactor(&state, factorRange)
	if err != nil {
		t.Fatal(err)
	}
	if factor < minimum || factor >= maximum {
		t.Fatalf("factor sorteado %v fuera de [%v,%v)", factor, minimum, maximum)
	}
	_ = control.Uint32()
	if got, want := state.RNGState, control.State(); got != want {
		t.Fatalf("estado RNG tras sorteo = %d, se esperaba %d", got, want)
	}
}

func TestRandomDamageFactorRejectsMissingRange(t *testing.T) {
	if _, err := rules.RandomDamageFactor(nil, data.FloatRange{}); err == nil {
		t.Fatal("se aceptó la ausencia del estado")
	}
	state := model.NewState(8, model.Config{})
	if _, err := rules.RandomDamageFactor(&state, data.FloatRange{}); err == nil {
		t.Fatal("se aceptó el rango pendiente")
	}
}
