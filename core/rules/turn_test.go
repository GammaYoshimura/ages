package rules_test

import (
	"testing"

	"edades/core/events"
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

func TestFinalizarDia(t *testing.T) {
	state := model.NewState(1, model.Config{})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	result, emitted, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 4})
	if err != nil {
		t.Fatal(err)
	}
	if result.ActivePlayer != 2 {
		t.Fatalf("jugador activo = %d, se esperaba 2", result.ActivePlayer)
	}
	if len(emitted) != 1 || emitted[0].Type != events.TurnChanged || emitted[0].ActivePlayer == nil || *emitted[0].ActivePlayer != 2 {
		t.Fatalf("evento de turno = %+v", emitted)
	}
	if result.Players[0].LastSequence == nil || *result.Players[0].LastSequence != 4 {
		t.Fatalf("secuencia del jugador no registrada: %+v", result.Players[0].LastSequence)
	}
	if state.ActivePlayer != 1 || state.Players[0].LastSequence != nil {
		t.Fatal("Apply mutó el estado de entrada")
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
