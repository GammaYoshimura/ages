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
	state := model.NewState(1, model.Config{TurnCounterMode: model.TurnCounterPerPlayer})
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

func TestFinalizarDiaReiniciaLimiteUTC(t *testing.T) {
	state := model.NewState(1, model.Config{TurnLimitMS: 1_000, TurnCounterMode: model.TurnCounterPerPlayer})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	if err := state.StartTurnAt(1_000); err != nil {
		t.Fatal(err)
	}
	nowMS := int64(1_500)
	result, _, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1, NowMS: &nowMS})
	if err != nil {
		t.Fatal(err)
	}
	if result.TurnDeadlineUTC == nil || result.TurnDeadlineUTC.UnixMilli() != 2_500 {
		t.Fatalf("límite del siguiente turno = %v, se esperaban 2500 ms", result.TurnDeadlineUTC)
	}
}

func TestContadorDia(t *testing.T) {
	t.Run("por jugador", func(t *testing.T) {
		state := turnFixture(model.TurnCounterPerPlayer, 1)
		result, _, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1})
		if err != nil || result.Turn != 1 {
			t.Fatalf("turno tras finalizar día = %d, %v; se esperaba 1", result.Turn, err)
		}
	})
	t.Run("por ronda", func(t *testing.T) {
		state := turnFixture(model.TurnCounterPerRound, 1)
		result, _, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1})
		if err != nil || result.Turn != 0 {
			t.Fatalf("turno a mitad de ronda = %d, %v; se esperaba 0", result.Turn, err)
		}
		state.ActivePlayer = 2
		result, _, err = rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 2, Sequence: 1})
		if err != nil || result.Turn != 1 {
			t.Fatalf("turno al cerrar ronda = %d, %v; se esperaba 1", result.Turn, err)
		}
	})
	t.Run("sin modo", func(t *testing.T) {
		state := turnFixture("", 1)
		before := state.Clone()
		if _, _, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1}); err == nil {
			t.Fatal("se aceptó una partida sin modo de contador")
		}
		if state.Turn != before.Turn || state.ActivePlayer != before.ActivePlayer {
			t.Fatal("la configuración ausente mutó el estado")
		}
	})
}

func TestRestauracion(t *testing.T) {
	state := turnFixture(model.TurnCounterPerPlayer, 1)
	state.Units = map[model.UnitID]model.Unit{
		1: {ID: 1, Owner: 1, MovementPerTurn: 5, MovementLeft: 1, ActionsPerTurn: 2, ActionsLeft: 0},
		2: {ID: 2, Owner: 2, MovementPerTurn: 4, MovementLeft: 0, ActionsPerTurn: 3, ActionsLeft: 1},
	}
	result, _, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Units[2]; got.MovementLeft != got.MovementPerTurn || got.ActionsLeft != got.ActionsPerTurn {
		t.Fatalf("unidad entrante no restaurada: %+v", got)
	}
	if got := result.Units[1]; got.MovementLeft != 1 || got.ActionsLeft != 0 {
		t.Fatalf("unidad del jugador saliente se restauró: %+v", got)
	}
	if got := state.Units[2]; got.MovementLeft != 0 || got.ActionsLeft != 1 {
		t.Fatalf("la restauración mutó el estado de entrada: %+v", got)
	}
}

func TestExpiracion(t *testing.T) {
	state := model.NewState(1, model.Config{TurnLimitMS: 1_000, TurnCounterMode: model.TurnCounterPerPlayer})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	if err := state.StartTurnAt(1_000); err != nil {
		t.Fatal(err)
	}

	before, emitted, err := rules.Tick(state, 1_999)
	if err != nil || len(emitted) != 0 || before.ActivePlayer != 1 {
		t.Fatalf("Tick antes del límite = jugador %d, eventos %v, error %v", before.ActivePlayer, emitted, err)
	}
	result, emitted, err := rules.Tick(state, 2_000)
	if err != nil {
		t.Fatal(err)
	}
	if result.ActivePlayer != 2 || result.Turn != 1 || len(emitted) != 1 || emitted[0].Type != events.TurnChanged {
		t.Fatalf("Tick vencido = estado %+v, eventos %+v", result, emitted)
	}
	if result.TurnDeadlineUTC == nil || result.TurnDeadlineUTC.UnixMilli() != 3_000 {
		t.Fatalf("nuevo límite = %v, se esperaban 3000 ms", result.TurnDeadlineUTC)
	}
	if state.ActivePlayer != 1 || state.Turn != 0 || state.TurnDeadlineUTC.UnixMilli() != 2_000 {
		t.Fatal("Tick mutó el estado de entrada")
	}
}

func TestFinPartidaGancho(t *testing.T) {
	state := turnFixture(model.TurnCounterPerPlayer, 1)
	condition := func(result model.GameState) (model.PlayerID, bool) {
		return 1, result.ActivePlayer == 2
	}
	result, emitted, err := rules.ApplyWithVictoryCondition(state,
		rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1}, condition)
	if err != nil {
		t.Fatal(err)
	}
	if result.Phase != model.PhaseEnd || result.Winner == nil || *result.Winner != 1 {
		t.Fatalf("resultado de victoria = fase %q, ganador %v", result.Phase, result.Winner)
	}
	if len(emitted) != 2 || emitted[1].Type != events.MatchEnded || emitted[1].Winner == nil || *emitted[1].Winner != 1 {
		t.Fatalf("eventos de fin de partida = %+v", emitted)
	}
	if state.Phase != model.PhaseTurn || state.Winner != nil {
		t.Fatal("la condición de victoria mutó el estado de entrada")
	}
}

func TestRendirse(t *testing.T) {
	state := turnFixture(model.TurnCounterPerPlayer, 1)
	result, emitted, err := rules.Apply(state, rules.Command{Type: "RENDIRSE", PlayerID: 1, Sequence: 5})
	if err != nil {
		t.Fatal(err)
	}
	if result.Phase != model.PhaseEnd || result.Winner == nil || *result.Winner != 2 {
		t.Fatalf("resultado de rendición = fase %q, ganador %v", result.Phase, result.Winner)
	}
	if len(emitted) != 1 || emitted[0].Type != events.MatchEnded || emitted[0].Winner == nil || *emitted[0].Winner != 2 {
		t.Fatalf("evento de rendición = %+v", emitted)
	}
	if state.Phase != model.PhaseTurn || state.Winner != nil {
		t.Fatal("RENDIRSE mutó el estado de entrada")
	}
}

func TestRendirseAmbiguo(t *testing.T) {
	state := model.NewState(1, model.Config{})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}, {ID: 3}}
	result, emitted, err := rules.Apply(state, rules.Command{Type: "RENDIRSE", PlayerID: 1, Sequence: 1})
	if err == nil || len(emitted) != 0 || result.Phase != model.PhaseTurn || result.Winner != nil {
		t.Fatalf("rendición con varios rivales = estado %+v, eventos %+v, error %v", result, emitted, err)
	}
}

func turnFixture(mode model.TurnCounterMode, active model.PlayerID) model.GameState {
	state := model.NewState(1, model.Config{TurnCounterMode: mode})
	state.ActivePlayer = active
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	return state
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
