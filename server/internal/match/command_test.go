package match_test

import (
	"encoding/json"
	"testing"

	"edades/core/model"
	"edades/core/rules"
	"edades/server/internal/match"
)

func TestComandoDuplicado(t *testing.T) {
	lastSequence := uint64(7)
	state := model.NewState(1, model.Config{})
	state.ActivePlayer = 1
	state.Players = []model.Player{{ID: 1, LastSequence: &lastSequence}, {ID: 2}}
	message := match.CommandMessage{CommandID: "c-0007", Sequence: 7, Command: "MOVER"}
	err := rules.Validate(state, message.RuleCommand(1, nil))
	if err == nil {
		t.Fatal("se aceptó una secuencia duplicada")
	}
	encoded, err := match.CommandErrorEnvelope(message.CommandID, err)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := match.DecodeEnvelope(encoded)
	if err != nil {
		t.Fatal(err)
	}
	var body match.CommandErrorMessage
	if err := json.Unmarshal(envelope.Body, &body); err != nil {
		t.Fatal(err)
	}
	if envelope.Type != "error_comando" || body.CommandID != "c-0007" || body.Code != "COMANDO_DUPLICADO" {
		t.Fatalf("respuesta = tipo %q, cuerpo %+v", envelope.Type, body)
	}
}
