package model

import (
	"testing"

	"edades/core/rng"
)

func TestNewState(t *testing.T) {
	const seed = 41
	state := NewState(seed, Config{})
	if state.Seed != seed || state.RNGState != rng.New(seed).State() {
		t.Fatalf("semilla o estado aleatorio inesperado: %+v", state)
	}
	if state.Phase != PhaseTurn || state.Turn != 0 || state.ActivePlayer != 0 || state.IDs != 0 {
		t.Fatalf("estado inicial inesperado: %+v", state)
	}
	if state.Config.TurnLimitMS != 60_000 {
		t.Errorf("límite predeterminado = %d ms, se esperaba 60000 ms", state.Config.TurnLimitMS)
	}
	configured := NewState(seed, Config{TurnLimitMS: 30_000})
	if configured.Config.TurnLimitMS != 30_000 {
		t.Errorf("límite configurado = %d ms, se esperaba 30000 ms", configured.Config.TurnLimitMS)
	}
}
