package match_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"edades/core/model"
	"edades/server/internal/match"
)

func TestEstadoCompleto(t *testing.T) {
	state := model.NewState(42, model.Config{})
	state.ActivePlayer = 7
	state.Players = []model.Player{{ID: 7}, {ID: 9}}
	encoded, err := match.CompleteStateMessage("p-demo", 12, state, 9)
	if err != nil {
		t.Fatal(err)
	}
	envelope, err := match.DecodeEnvelope(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if envelope.Type != "estado_completo" {
		t.Fatalf("tipo de mensaje = %q", envelope.Type)
	}
	var body match.CompleteState
	if err := json.Unmarshal(envelope.Body, &body); err != nil {
		t.Fatal(err)
	}
	if body.MatchID != "p-demo" || body.StateSequence != 12 || !reflect.DeepEqual(body.State, state) {
		t.Fatalf("estado completo = %+v", body)
	}
	body.State.ActivePlayer = 99
	if state.ActivePlayer != 7 {
		t.Fatal("View comparte el estado original")
	}
}
