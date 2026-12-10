package model

import (
	"math"
	"testing"
	"time"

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

func TestLimiteTurno(t *testing.T) {
	state := NewState(1, Config{TurnLimitMS: 30_000})
	if err := state.StartTurnAt(1_000); err != nil {
		t.Fatal(err)
	}
	if state.TurnDeadlineUTC == nil || state.TurnDeadlineUTC.UnixMilli() != 31_000 || state.TurnDeadlineUTC.Location() != time.UTC {
		t.Fatalf("límite UTC = %v, se esperaba 31000 ms en UTC", state.TurnDeadlineUTC)
	}
	clone := state.Clone()
	*clone.TurnDeadlineUTC = clone.TurnDeadlineUTC.Add(time.Second)
	if state.TurnDeadlineUTC.UnixMilli() != 31_000 {
		t.Fatal("Clone comparte el límite UTC")
	}
}

func TestLimiteTurnoConfigInvalida(t *testing.T) {
	for _, limit := range []int64{-1, math.MaxInt64} {
		state := NewState(1, Config{TurnLimitMS: limit})
		if err := state.StartTurnAt(0); err == nil {
			t.Errorf("StartTurnAt aceptó límite inválido %d ms", limit)
		}
	}
}
