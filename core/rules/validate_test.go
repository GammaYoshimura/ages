package rules_test

import (
	"errors"
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestValidacionComun(t *testing.T) {
	lastSequence := uint64(7)
	state := model.NewState(1, model.Config{})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1, LastSequence: &lastSequence}, {ID: 2}}
	state.Units = map[model.UnitID]model.Unit{
		3: {ID: 3, Owner: 1},
		4: {ID: 4, Owner: 2},
	}
	unitID := model.UnitID(3)

	tests := []struct {
		name string
		cmd  rules.Command
		code rules.ErrorCode
	}{
		{name: "fuera de turno", cmd: rules.Command{PlayerID: 2, Sequence: 8}, code: rules.ErrorOutOfTurn},
		{name: "secuencia duplicada", cmd: rules.Command{PlayerID: 1, Sequence: 7}, code: rules.ErrorDuplicate},
		{name: "secuencia antigua", cmd: rules.Command{PlayerID: 1, Sequence: 6}, code: rules.ErrorDuplicate},
		{name: "unidad ajena", cmd: rules.Command{PlayerID: 1, Sequence: 8, UnitID: ptr(model.UnitID(4))}, code: rules.ErrorForeignUnit},
		{name: "unidad inexistente", cmd: rules.Command{PlayerID: 1, Sequence: 8, UnitID: ptr(model.UnitID(5))}, code: rules.ErrorForeignUnit},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			before := state.Clone()
			err := rules.Validate(state, test.cmd)
			var commandErr *rules.CommandError
			if !errors.As(err, &commandErr) || commandErr.Code != test.code {
				t.Fatalf("Validate() error = %v, want code %s", err, test.code)
			}
			if state.Players[0].LastSequence == nil || *state.Players[0].LastSequence != *before.Players[0].LastSequence {
				t.Fatal("Validate() mutó la secuencia del estado")
			}
		})
	}

	if err := rules.Validate(state, rules.Command{PlayerID: 1, Sequence: 8, UnitID: &unitID}); err != nil {
		t.Fatalf("Validate() comando válido: %v", err)
	}
}

func TestCloneCopiaUltimaSecuencia(t *testing.T) {
	sequence := uint64(4)
	state := model.NewState(1, model.Config{})
	state.Players = []model.Player{{ID: 1, LastSequence: &sequence}}
	clone := state.Clone()
	*clone.Players[0].LastSequence = 5
	if *state.Players[0].LastSequence != 4 {
		t.Fatal("Clone comparte el puntero LastSequence")
	}
}

func ptr[T any](value T) *T { return &value }
