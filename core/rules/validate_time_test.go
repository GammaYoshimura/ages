package rules_test

import (
	"errors"
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestRechazoTrasVencer(t *testing.T) {
	state := model.NewState(1, model.Config{TurnLimitMS: 1_000, TurnCounterMode: model.TurnCounterPerPlayer})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}, {ID: 2}}
	if err := state.StartTurnAt(1_000); err != nil {
		t.Fatal(err)
	}
	nowMS := int64(2_000)
	command := rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1, NowMS: &nowMS}
	result, events, err := rules.Apply(state, command)
	var commandErr *rules.CommandError
	if !errors.As(err, &commandErr) || commandErr.Code != rules.ErrorTimeExpired {
		t.Fatalf("Apply() error = %v, se esperaba TIEMPO_AGOTADO", err)
	}
	if len(events) != 0 || result.ActivePlayer != state.ActivePlayer || result.Turn != state.Turn {
		t.Fatal("el comando vencido cambió el estado o generó eventos")
	}
}

func TestComandoRequiereHoraServidorConLimite(t *testing.T) {
	state := model.NewState(1, model.Config{TurnLimitMS: 1_000, TurnCounterMode: model.TurnCounterPerPlayer})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1}}
	if err := state.StartTurnAt(1_000); err != nil {
		t.Fatal(err)
	}
	if _, _, err := rules.Apply(state, rules.Command{Type: "FINALIZAR_DIA", PlayerID: 1, Sequence: 1}); err == nil {
		t.Fatal("se aceptó un comando sin la hora inyectada por el servidor")
	}
}
