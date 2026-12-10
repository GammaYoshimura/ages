package rules_test

import (
	"reflect"
	"testing"

	"edades/core/model"
	"edades/core/rules"
)

func TestHooksOrden(t *testing.T) {
	var got []string
	hooks := []rules.StartTurnHook{
		{Stage: rules.StageOrders, Run: func(*model.GameState) error { got = append(got, "ordenes"); return nil }},
		{Stage: rules.StageProduction, Run: func(*model.GameState) error { got = append(got, "produccion"); return nil }},
		{Stage: rules.StageConstruction, Run: func(*model.GameState) error { got = append(got, "construccion"); return nil }},
		{Stage: rules.StageProduction, Run: func(*model.GameState) error { got = append(got, "produccion-2"); return nil }},
	}
	if err := rules.RunStartTurnHooks(new(model.GameState), hooks); err != nil {
		t.Fatal(err)
	}
	want := []string{"produccion", "produccion-2", "construccion", "ordenes"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("orden de hooks = %v, se esperaba %v", got, want)
	}
}
