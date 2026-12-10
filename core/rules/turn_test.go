package rules_test

import (
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestSiguienteJugador(t *testing.T) {
	state := model.NewState(1, model.Config{})
	state.Players = []model.Player{{ID: 0}, {ID: 1}, {ID: 2}}
	for current, want := range []model.PlayerID{1, 2, 0} {
		state.ActivePlayer = model.PlayerID(current)
		got, err := rules.NextPlayer(state)
		if err != nil || got != want {
			t.Fatalf("NextPlayer(%d) = %d, %v; se esperaba %d", current, got, err, want)
		}
	}
}

func TestSiguienteJugadorIDsNoContiguos(t *testing.T) {
	state := model.NewState(1, model.Config{})
	state.ActivePlayer = 9
	state.Players = []model.Player{{ID: 9}, {ID: 42}, {ID: 101}}
	got, err := rules.NextPlayer(state)
	if err != nil || got != 42 {
		t.Fatalf("NextPlayer() = %d, %v; se esperaba 42", got, err)
	}
}

func TestSiguienteJugadorEstadoInvalido(t *testing.T) {
	state := model.NewState(1, model.Config{})
	if _, err := rules.NextPlayer(state); err == nil {
		t.Fatal("se aceptó una partida sin jugadores")
	}
	state.Players = []model.Player{{ID: 1}}
	if _, err := rules.NextPlayer(state); err == nil {
		t.Fatal("se aceptó un jugador activo inexistente")
	}
}
