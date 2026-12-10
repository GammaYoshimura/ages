package rules_test

import (
	"reflect"
	"strings"
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestApplyDesconocido(t *testing.T) {
	state := model.NewState(42, model.Config{})
	result, events, err := rules.Apply(state, rules.Command{Type: "COMANDO_FICTICIO"})
	if err == nil || !strings.Contains(err.Error(), "comando desconocido") {
		t.Fatalf("se esperaba un comando desconocido, se obtuvo %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("un comando desconocido generó eventos: %+v", events)
	}
	if !reflect.DeepEqual(result, state) {
		t.Fatalf("el rechazo cambió el estado: %+v", result)
	}
}
